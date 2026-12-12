package messagecenter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

type mailRecorder struct{ sent []string }

func (*mailRecorder) Enabled() bool { return true }
func (m *mailRecorder) Send(to, _, _ string) error {
	m.sent = append(m.sent, to)
	return nil
}

type smsRecorder struct {
	sent []string
	err  error
}

func (*smsRecorder) Enabled() bool { return true }
func (s *smsRecorder) Send(phone string) error {
	s.sent = append(s.sent, phone)
	return s.err
}

func fixture(t *testing.T) (*Service, *mailRecorder, *smsRecorder) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { connection.Close() })
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.UserNotificationSetting{}, &model.UserBinding{},
		&model.VerifyCode{}, &model.Message{}, &model.MessageReceipt{}, &model.MessageDelivery{}))
	mailer, sms := &mailRecorder{}, &smsRecorder{}
	return New(db, mailer, sms), mailer, sms
}

func fixtureUser(t *testing.T, svc *Service, name string) model.User {
	t.Helper()
	user := model.User{ID: uuid.NewString(), Username: name, Email: name + "@example.test"}
	require.NoError(t, svc.db.Create(&user).Error)
	return user
}

func TestPublishRollsBackAndReadStateBelongsToRecipient(t *testing.T) {
	svc, _, _ := fixture(t)
	author := fixtureUser(t, svc, "author")
	recipient := fixtureUser(t, svc, "recipient")
	req := publishRequest{
		ID: uuid.NewString(), Kind: kindMessage, Audience: audienceSelected,
		Title: "通知", Content: "正文", UserIDs: []string{recipient.ID, uuid.NewString()},
	}
	_, err := svc.publish(t.Context(), author.ID, req)
	require.ErrorIs(t, err, errInvalidRecipient)
	req.UserIDs = []string{recipient.ID, recipient.ID}
	result, err := svc.publish(t.Context(), author.ID, req)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.RecipientCount)
	_, err = svc.publish(t.Context(), author.ID, req)
	require.ErrorIs(t, err, errAlreadyPublished)
	summary, err := svc.inbox(t.Context(), recipient.ID, inboxQuery{Summary: true})
	require.NoError(t, err)
	require.Len(t, summary.Items, 1)
	require.Equal(t, req.Title, summary.Items[0].Title)
	require.Empty(t, summary.Items[0].Content)
	_, err = svc.inboxDetail(t.Context(), author.ID, result.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	detail, err := svc.inboxDetail(t.Context(), recipient.ID, result.ID)
	require.NoError(t, err)
	require.Equal(t, req.Content, detail.Content)
	require.Nil(t, detail.ReadAt)
	require.ErrorIs(t, svc.markRead(t.Context(), author.ID, result.ID), gorm.ErrRecordNotFound)
	require.NoError(t, svc.markRead(t.Context(), recipient.ID, result.ID))
	read, err := svc.inbox(t.Context(), recipient.ID, inboxQuery{Status: "read"})
	require.NoError(t, err)
	require.Len(t, read.Items, 1)
	require.EqualValues(t, 0, read.Unread)
	require.NotNil(t, read.Items[0].ReadAt)
}

func TestDeliverySkipsOptOutAndUnverifiedPhoneWithoutResending(t *testing.T) {
	svc, mailer, sms := fixture(t)
	sms.err = errors.New("provider rejected the SMS")
	recipient := fixtureUser(t, svc, "verified")
	unverified := fixtureUser(t, svc, "unverified")
	optedOut := fixtureUser(t, svc, "opted-out")
	now := time.Now().UTC()
	verifiedPhone := "13900000001"
	bindings := []model.UserBinding{
		{ID: uuid.NewString(), UserID: recipient.ID, Provider: model.BindingProviderPhone, Account: verifiedPhone, BoundAt: now},
		{ID: uuid.NewString(), UserID: unverified.ID, Provider: model.BindingProviderPhone, Account: "13900000002", BoundAt: now},
	}
	require.NoError(t, svc.db.Create(&bindings).Error)
	require.NoError(t, svc.db.Create(&model.VerifyCode{
		Phone: verifiedPhone, Scene: "bind_phone", Used: true, CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}).Error)
	setting := model.UserNotificationSetting{UserID: optedOut.ID, Key: "system-message"}
	require.NoError(t, svc.db.Create(&setting).Error)

	result, err := svc.publish(t.Context(), recipient.ID, publishRequest{
		ID: uuid.NewString(), Kind: kindAnnouncement, Audience: audienceAll,
		Title: "公告", Content: "正文", Channels: channels{Email: true, SMS: true},
	})
	require.NoError(t, err)
	require.EqualValues(t, 3, result.RecipientCount)
	fixtureUser(t, svc, "later")
	require.NoError(t, svc.processDeliveries(t.Context()))
	require.NoError(t, svc.processDeliveries(t.Context()))
	require.ElementsMatch(t, []string{recipient.Email, unverified.Email}, mailer.sent)
	require.Equal(t, []string{verifiedPhone}, sms.sent)
	publications, err := svc.published(t.Context(), pagination{})
	require.NoError(t, err)
	require.Len(t, publications.Items, 1)
	require.ElementsMatch(t, []deliveryCount{
		{channelEmail, deliverySubmitted, 2}, {channelEmail, deliverySkipped, 1},
		{channelSMS, deliveryFailed, 1}, {channelSMS, deliverySkipped, 2},
	}, publications.Items[0].Deliveries)
}

type receiptMailer struct {
	mailRecorder
	accepted chan struct{}
	resume   chan struct{}
}

func (m *receiptMailer) SendWithReceipt(to, subject, body string) (string, error) {
	close(m.accepted)
	<-m.resume
	return "message-id", m.Send(to, subject, body)
}

func TestDrainInFlightReceipt(t *testing.T) {
	svc, _, _ := fixture(t)
	user := fixtureUser(t, svc, "reader")
	sender := &receiptMailer{accepted: make(chan struct{}), resume: make(chan struct{})}
	svc.mail = sender
	_, err := svc.publish(t.Context(), user.ID, publishRequest{ID: uuid.NewString(), Kind: kindAnnouncement, Audience: audienceAll, Title: "公告", Content: "正文", Channels: channels{Email: true}})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); svc.Run(ctx) }()
	select {
	case <-sender.accepted:
	case <-time.After(5 * time.Second):
		close(sender.resume)
		t.Fatal("send did not start")
	}
	cancel()
	close(sender.resume)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not exit")
	}
	require.NoError(t, svc.processDeliveries(t.Context()))
	var job model.MessageDelivery
	require.NoError(t, svc.db.First(&job).Error)
	require.Equal(t, deliverySubmitted, job.Status)
	require.Equal(t, "message-id", job.ProviderID)
	require.Len(t, sender.sent, 1)
}
