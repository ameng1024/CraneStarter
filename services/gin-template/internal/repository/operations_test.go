package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestMediaStatsExcludeDeletedAssets(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t, &model.MediaAsset{})
	repo := NewMediaRepository(db)
	cutoff := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rows := []model.MediaAsset{
		{ID: "a", Name: "news", Key: "one", Size: 100, Kind: "image", Scope: "article", CreatedAt: cutoff.Add(-time.Hour)},
		{ID: "b", Name: "cover", Key: "news/two", Size: 200, Kind: "image", Scope: "article", CreatedAt: cutoff},
		{ID: "c", Name: "news", Key: "three", Size: 300, Kind: "image", Scope: "profile", CreatedAt: cutoff},
		{ID: "d", Name: "clip", Key: "news/four", Size: 400, Kind: "video", Scope: "article", CreatedAt: cutoff},
	}
	for i := range rows {
		require.NoError(t, repo.Create(ctx, &rows[i]))
	}
	filter := MediaFilter{Kind: "image", Scope: "article", Keyword: catalogKeyword(db), Limit: 1}
	items, err := repo.List(ctx, filter)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "b", items[0].ID)
	total, err := repo.Count(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	found, err := repo.Get(ctx, "b")
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, "news/two", found.Key)

	require.NoError(t, repo.Delete(ctx, "b"))
	found, err = repo.Get(ctx, "b")
	require.NoError(t, err)
	require.Nil(t, found)
	total, err = repo.Count(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	counts, err := repo.KindCounts(ctx)
	require.NoError(t, err)
	require.Equal(t, map[string]int64{"image": 2, "video": 1}, counts)
	size, err := repo.TotalSize(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 800, size)
	recent, err := repo.CountSince(ctx, cutoff)
	require.NoError(t, err)
	require.EqualValues(t, 2, recent)
}

func TestAuditFiltersIncludeBothTimeBoundaries(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t, &model.AuditLog{})
	repo := NewAuditRepository(db)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	rows := []model.AuditLog{
		{Module: "content", Action: "update", ActorName: "Editor", Path: "/news", CreatedAt: start.Add(-time.Second)},
		{Module: "content", Action: "update", ActorName: "Editor", Path: "/news", CreatedAt: start},
		{Module: "content", Action: "update", ActorID: "edit", Body: "NEWS", CreatedAt: end},
		{Module: "content", Action: "update", ActorName: "Editor", Path: "/news", CreatedAt: end.Add(time.Second)},
		{Module: "content", Action: "create", ActorName: "Editor", Path: "/news", CreatedAt: start},
		{Module: "site", Action: "update", ActorName: "Editor", Body: "news", CreatedAt: start},
	}
	filter := AuditFilter{Module: " content ", Action: " update ", Keyword: catalogKeyword(db), StartAt: &start, EndAt: &end, Limit: 1}
	if db.Dialector.Name() == "postgres" {
		filter.Actor = "edit"
		rows = append(rows,
			model.AuditLog{Module: "content", Action: "update", ActorName: "other", Path: "/news", CreatedAt: end},
			model.AuditLog{Module: "content", Action: "update", ActorName: "Editor", Path: "/blog", CreatedAt: end})
	}
	for i := range rows {
		require.NoError(t, repo.Create(ctx, &rows[i]))
	}
	total, err := repo.Count(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	for offset, id := range []uint64{rows[2].ID, rows[1].ID} {
		filter.Offset = offset
		list, err := repo.List(ctx, filter)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, id, list[0].ID)
	}
	modules, err := repo.Modules(ctx)
	require.NoError(t, err)
	require.Equal(t, []string{"content", "site"}, modules)
}

func TestVersionPolicyUpdatePersistsDisabledStateAndPlatformOrder(t *testing.T) {
	ctx := t.Context()
	repo := NewAppVersionRepository(testdb.Open(t, &model.AppVersionPolicy{}))
	empty, err := repo.GetByPlatform(ctx, "android")
	require.NoError(t, err)
	require.Nil(t, empty)
	for _, platform := range []string{"harmonyos", "android", "ios"} {
		require.NoError(t, repo.Create(ctx, &model.AppVersionPolicy{
			ID: platform, Platform: platform, MinVersion: "1.1.0", Enabled: true,
		}))
	}
	android, err := repo.GetByPlatform(ctx, "android")
	require.NoError(t, err)
	require.NotNil(t, android)
	android.Enabled = false
	android.MinVersion = "1.2.0"
	require.NoError(t, repo.Update(ctx, android))
	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 3)
	for index, platform := range []string{"ios", "android", "harmonyos"} {
		require.Equal(t, platform, list[index].Platform)
		require.Equal(t, platform != "android", list[index].Enabled)
	}
	require.Equal(t, "1.2.0", list[1].MinVersion)
}
