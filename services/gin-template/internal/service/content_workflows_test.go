package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func field[T any](v T) *T { return &v }

func TestArticlePublicationAndCategoryLifecycle(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.Article{}, &model.ArticleCategory{})
	ctx := t.Context()
	u := model.User{ID: "editor", Username: "editor", Nickname: "编辑"}
	require.NoError(t, db.Create(&u).Error)
	s := NewArticleService(repository.NewArticleRepository(db), repository.NewUserRepository(db))
	category, err := s.CreateCategory(ctx, &dto.CategoryRequest{Name: " 教程 ", Sort: 1})
	require.NoError(t, err)
	_, err = s.CreateCategory(ctx, &dto.CategoryRequest{Name: "教程"})
	require.ErrorIs(t, err, ErrCategoryExists)
	other, err := s.CreateCategory(ctx, &dto.CategoryRequest{Name: "新闻", Sort: 2})
	require.NoError(t, err)
	_, err = s.UpdateCategory(ctx, other.ID, &dto.UpdateCategoryRequest{Name: field("教程")})
	require.ErrorIs(t, err, ErrCategoryExists)
	renamed, err := s.UpdateCategory(ctx, other.ID, &dto.UpdateCategoryRequest{Name: field(" 公告 "), Description: field(" 产品 "), Sort: field(3)})
	require.NoError(t, err)
	require.Equal(t, "公告", renamed.Name)
	require.Equal(t, 3, renamed.Sort)
	_, err = s.CreateArticle(ctx, u.ID, &dto.CreateArticleRequest{CategoryID: "missing"})
	require.ErrorIs(t, err, ErrCategoryNotFound)
	article, err := s.CreateArticle(ctx, u.ID, &dto.CreateArticleRequest{Title: "新功能", Content: "说明", CategoryID: category.ID})
	require.NoError(t, err)
	require.Equal(t, model.ArticleStatusDraft, article.Status)
	require.Empty(t, article.PublishedAt)
	require.Equal(t, "编辑", article.AuthorName)
	require.ErrorIs(t, s.DeleteCategory(ctx, category.ID), ErrCategoryInUse)
	_, err = s.UpdateArticle(ctx, article.ID, &dto.UpdateArticleRequest{CategoryID: field("missing")})
	require.ErrorIs(t, err, ErrCategoryNotFound)
	published, err := s.UpdateArticle(ctx, article.ID, &dto.UpdateArticleRequest{
		CategoryID: &other.ID, Title: field(" 更新 "), Summary: field(" 版本说明 "), Content: field("正文"), Cover: field("cover.png"), Status: field(model.ArticleStatusPublished),
	})
	require.NoError(t, err)
	require.NotEmpty(t, published.PublishedAt)
	require.Equal(t, "公告", published.CategoryName)
	require.NoError(t, s.DeleteCategory(ctx, category.ID))
	require.ErrorIs(t, s.DeleteCategory(ctx, category.ID), ErrCategoryNotFound)
	categories, err := s.ListCategories(ctx)
	require.NoError(t, err)
	require.Len(t, categories, 1)
	require.EqualValues(t, 1, categories[0].ArticleCount)
	page, err := s.ListArticles(ctx, &dto.ListArticlesRequest{Status: model.ArticleStatusPublished, CategoryID: other.ID})
	require.NoError(t, err)
	require.Equal(t, 10, page.PageSize)
	require.Len(t, page.List, 1)
	require.Equal(t, "更新", page.List[0].Title)
	require.EqualValues(t, 1, page.PublishedCount)
	require.Zero(t, page.DraftCount)
	saved, err := s.GetArticle(ctx, article.ID)
	require.NoError(t, err)
	require.Equal(t, "版本说明", saved.Summary)
	require.Equal(t, "正文", saved.Content)
	require.Equal(t, "cover.png", saved.Cover)
	draft, err := s.UpdateArticle(ctx, article.ID, &dto.UpdateArticleRequest{Status: field(model.ArticleStatusDraft)})
	require.NoError(t, err)
	require.Empty(t, draft.PublishedAt)
	require.NoError(t, s.DeleteArticle(ctx, article.ID))
	_, err = s.GetArticle(ctx, article.ID)
	require.ErrorIs(t, err, ErrArticleNotFound)
	_, err = s.UpdateArticle(ctx, article.ID, &dto.UpdateArticleRequest{})
	require.ErrorIs(t, err, ErrArticleNotFound)
	require.ErrorIs(t, s.DeleteArticle(ctx, article.ID), ErrArticleNotFound)
	require.NoError(t, s.DeleteCategory(ctx, other.ID))
}

func TestFeedbackSubmissionAndResolution(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.Feedback{})
	ctx := t.Context()
	require.NoError(t, db.Create(&model.User{ID: "reader", Username: "reader", Avatar: "head.png"}).Error)
	s := NewFeedbackService(repository.NewFeedbackRepository(db), repository.NewUserRepository(db))
	anon, err := s.Create(ctx, "", &dto.CreateFeedbackRequest{Kind: model.FeedbackKindSuggestion, Content: "希望能有离线模式"})
	require.NoError(t, err)
	guest, err := s.Get(ctx, anon.ID)
	require.NoError(t, err)
	require.Empty(t, guest.UserID)
	require.Equal(t, model.FeedbackSourceWeb, guest.Source)
	require.Equal(t, []string{}, guest.Images)
	const image = "https://example.test/issue.png"
	ticket, err := s.Create(ctx, " reader ", &dto.CreateFeedbackRequest{
		Kind: model.FeedbackKindExperience, Source: model.FeedbackSourceAndroid,
		Content: " 进入详情时图片无法显示 ", Images: []string{"", image, " " + image}, Contact: " example ",
	})
	require.NoError(t, err)
	list, err := s.List(ctx, &dto.ListFeedbacksRequest{Source: model.FeedbackSourceAndroid, Kind: model.FeedbackKindExperience})
	require.NoError(t, err)
	require.Len(t, list.List, 1)
	require.EqualValues(t, 2, list.PendingCount)
	require.EqualValues(t, 1, list.Total)
	require.Equal(t, []string{image}, list.List[0].Images)
	require.Equal(t, "reader", list.List[0].UserName)
	require.Equal(t, "head.png", list.List[0].UserAvatar)
	require.Equal(t, "example", list.List[0].Contact)
	_, err = s.Handle(ctx, ticket.ID, "staff", &dto.HandleFeedbackRequest{AdminNote: strings.Repeat("字", 501)})
	require.ErrorIs(t, err, ErrFeedbackInvalid)
	resolved, err := s.Handle(ctx, ticket.ID, "staff", &dto.HandleFeedbackRequest{AdminNote: " 已修复 "})
	require.NoError(t, err)
	require.NotEmpty(t, resolved.HandledAt)
	require.Equal(t, model.FeedbackStatusDone, resolved.Status)
	_, err = s.Handle(ctx, ticket.ID, "second", &dto.HandleFeedbackRequest{AdminNote: "修改"})
	require.ErrorIs(t, err, ErrFeedbackAlreadyHandled)
	list, err = s.List(ctx, &dto.ListFeedbacksRequest{Status: model.FeedbackStatusDone, Page: 1, PageSize: 1})
	require.NoError(t, err)
	require.EqualValues(t, 1, list.DoneCount)
	require.EqualValues(t, 1, list.PendingCount)
	require.Len(t, list.List, 1)
	require.Equal(t, "staff", list.List[0].HandledBy)
	require.Equal(t, "已修复", list.List[0].AdminNote)
	_, err = s.Get(ctx, "missing")
	require.ErrorIs(t, err, ErrFeedbackNotFound)
	_, err = s.Handle(ctx, "missing", "staff", &dto.HandleFeedbackRequest{})
	require.ErrorIs(t, err, ErrFeedbackNotFound)
}

func TestFeedbackValidationCountsCharacters(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.Feedback{})
	s := NewFeedbackService(repository.NewFeedbackRepository(db), repository.NewUserRepository(db))
	for _, tc := range []struct {
		name   string
		change func(*dto.CreateFeedbackRequest)
	}{
		{"kind", func(r *dto.CreateFeedbackRequest) { r.Kind = "未知" }},
		{"source", func(r *dto.CreateFeedbackRequest) { r.Source = "unknown" }},
		{"short", func(r *dto.CreateFeedbackRequest) { r.Content = " " + strings.Repeat("字", 7) }},
		{"long", func(r *dto.CreateFeedbackRequest) { r.Content = strings.Repeat("字", 801) }},
		{"contact", func(r *dto.CreateFeedbackRequest) { r.Contact = strings.Repeat("字", 121) }},
		{"image count", func(r *dto.CreateFeedbackRequest) { r.Images = make([]string, 4) }},
		{"image length", func(r *dto.CreateFeedbackRequest) { r.Images = []string{strings.Repeat("a", 501)} }},
		{"invalid image", func(r *dto.CreateFeedbackRequest) { r.Images = []string{"bad url"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := &dto.CreateFeedbackRequest{Kind: model.FeedbackKindOther, Content: strings.Repeat("字", 8)}
			tc.change(req)
			_, err := s.Create(t.Context(), "", req)
			require.ErrorIs(t, err, ErrFeedbackInvalid)
		})
	}
	for _, n := range []int{8, 800} {
		_, err := s.Create(t.Context(), "", &dto.CreateFeedbackRequest{Kind: model.FeedbackKindOther, Content: strings.Repeat("字", n), Contact: strings.Repeat("人", 120)})
		require.NoError(t, err)
	}
	list, err := s.List(t.Context(), &dto.ListFeedbacksRequest{})
	require.NoError(t, err)
	require.EqualValues(t, 2, list.Total)
}
