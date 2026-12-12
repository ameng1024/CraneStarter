package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

// These queries use PostgreSQL ILIKE. Keep the SQLite fallback for portable filter tests.
func catalogKeyword(db *gorm.DB) string {
	if db.Dialector.Name() == "postgres" {
		return "NeWs"
	}
	return ""
}

func TestArticleCountsFollowPaginationAndSoftDeletion(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t, &model.Article{}, &model.ArticleCategory{})
	repo := NewArticleRepository(db)
	category := &model.ArticleCategory{ID: "column", Name: "专栏"}
	require.NoError(t, repo.CreateCategory(ctx, category))
	category.Name = "新闻"
	require.NoError(t, repo.UpdateCategory(ctx, category))
	found, err := repo.GetCategoryByName(ctx, "新闻")
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, category.ID, found.ID)
	base := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	rows := []model.Article{
		{ID: "a", CategoryID: "column", Title: "News One", Status: "published", UpdatedAt: base},
		{ID: "b", CategoryID: "column", Title: "专栏二", Summary: "news two", Status: "published", UpdatedAt: base.Add(time.Hour)},
		{ID: "c", CategoryID: "column", Title: "News Draft", Status: "draft", UpdatedAt: base.Add(2 * time.Hour)},
		{ID: "d", CategoryID: "other", Title: "News Other", Status: "published", UpdatedAt: base.Add(3 * time.Hour)},
	}
	for i := range rows {
		require.NoError(t, repo.CreateArticle(ctx, &rows[i]))
	}
	filter := ArticleFilter{CategoryID: "column", Status: "published", Keyword: catalogKeyword(db)}
	total, err := repo.CountArticles(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	for index, id := range []string{"b", "a"} {
		page, err := repo.ListArticles(ctx, filter, index, 1)
		require.NoError(t, err)
		require.Len(t, page, 1)
		require.Equal(t, id, page[0].ID)
	}
	drafts, err := repo.CountArticlesByStatus(ctx, "draft")
	require.NoError(t, err)
	require.EqualValues(t, 1, drafts)
	require.NoError(t, repo.DeleteArticle(ctx, "b"))
	missing, err := repo.GetArticle(ctx, "b")
	require.NoError(t, err)
	require.Nil(t, missing)
	counts, err := repo.CountByCategory(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 2, counts["column"])
	total, err = repo.CountArticles(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.NoError(t, repo.DeleteArticle(ctx, "a"))
	require.NoError(t, repo.DeleteArticle(ctx, "c"))
	require.NoError(t, repo.DeleteCategory(ctx, category.ID))
	require.NoError(t, repo.CreateCategory(ctx, &model.ArticleCategory{ID: "new", Name: "新闻"}))
	categories, err := repo.ListCategories(ctx)
	require.NoError(t, err)
	require.Len(t, categories, 1)
	require.Equal(t, "new", categories[0].ID)
}

func TestSiteSortingAndPlacementCounts(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t, &model.SiteAsset{})
	repo := NewSiteAssetRepository(db)
	rows := []model.SiteAsset{
		{ID: "last", Title: "News", Position: "home", Type: "banner", Sort: 20},
		{ID: "first", Title: "News", Position: "home", Type: "banner", Sort: 10},
		{ID: "disabled", Title: "News", Position: "home", Type: "ug", Status: "disabled"},
		{ID: "other", Title: "News", Position: "detail", Type: "ug"},
	}
	for i := range rows {
		require.NoError(t, repo.Create(ctx, &rows[i]))
	}
	visible, err := repo.ListEnabled(ctx, "home")
	require.NoError(t, err)
	require.Len(t, visible, 2)
	require.Equal(t, "first", visible[0].ID)
	require.Equal(t, "last", visible[1].ID)
	counts, err := repo.CountByType(ctx, "home")
	require.NoError(t, err)
	require.EqualValues(t, 2, counts["banner"])
	require.EqualValues(t, 1, counts["ug"])
	filter := SiteAssetFilter{Position: "home", Type: "banner", Status: "enabled", Keyword: catalogKeyword(db)}
	total, err := repo.Count(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	second, err := repo.List(ctx, filter, 1, 1)
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.Equal(t, "last", second[0].ID)
	second[0].Status = "disabled"
	require.NoError(t, repo.Update(ctx, second[0]))
	require.NoError(t, repo.Delete(ctx, "first"))
	visible, err = repo.ListEnabled(ctx, "home")
	require.NoError(t, err)
	require.Empty(t, visible)
	missing, err := repo.Get(ctx, "first")
	require.NoError(t, err)
	require.Nil(t, missing)
}

func TestFeedbackCountsAndFilters(t *testing.T) {
	db := testdb.Open(t, &model.Feedback{})
	repo := NewFeedbackRepository(db)
	ctx := t.Context()
	rows := []model.Feedback{
		{ID: "target", Kind: "其他", Source: "android", Content: "report", Contact: "news@example.test"},
		{ID: "handled", Kind: "其他", Source: "android", Content: "News", Status: "done"},
		{ID: "web", Kind: "其他", Source: "web", Content: "News"},
		{ID: "kind", Kind: "功能建议", Source: "android", Content: "News"},
	}
	for i := range rows {
		require.NoError(t, repo.Create(ctx, &rows[i]))
	}
	filter := FeedbackFilter{Status: "pending", Kind: "其他", Source: "android", Keyword: catalogKeyword(db)}
	total, err := repo.Count(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	page, err := repo.List(ctx, filter, 0, 10)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, "target", page[0].ID)
	counts, err := repo.CountByStatus(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 3, counts["pending"])
	require.EqualValues(t, 1, counts["done"])
	ticket, err := repo.Get(ctx, "missing")
	require.NoError(t, err)
	require.Nil(t, ticket)
}

func TestDictionaryValueUniquenessIsScopedToCode(t *testing.T) {
	db := testdb.Open(t, &model.DictType{}, &model.DictItem{})
	ctx := t.Context()
	repo := NewDictionaryRepository(db)
	for _, code := range []string{"news", "topic"} {
		require.NoError(t, repo.CreateType(ctx, &model.DictType{ID: code, Code: code, Name: code}))
		require.NoError(t, repo.CreateItem(ctx, &model.DictItem{ID: code + "1", DictCode: code, Value: "news", Label: "新闻", Status: "enabled"}))
	}
	types, err := repo.ListTypes(ctx, catalogKeyword(db))
	require.NoError(t, err)
	if db.Dialector.Name() == "postgres" {
		require.Len(t, types, 1)
		require.Equal(t, "news", types[0].Code)
	}
	item, err := repo.FindItemByValue(ctx, "news", "news", "news1")
	require.NoError(t, err)
	require.Nil(t, item)
	value, err := repo.FindItemByValue(ctx, "news", "news", "")
	require.NoError(t, err)
	require.NotNil(t, value)
	value.Color = "green"
	require.NoError(t, repo.UpdateItem(ctx, value))
	items, err := repo.ListItems(ctx, "news", catalogKeyword(db), "enabled")
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "green", items[0].Color)
	require.NoError(t, repo.DeleteType(ctx, "news"))
	counts, err := repo.CountItems(ctx)
	require.NoError(t, err)
	require.Zero(t, counts["news"])
	require.EqualValues(t, 1, counts["topic"])
	other, err := repo.GetItem(ctx, "topic1")
	require.NoError(t, err)
	require.NotNil(t, other)
	require.NoError(t, repo.DeleteItem(ctx, other.ID))
}

func TestUserDirectorySortingAndEmptyLogins(t *testing.T) {
	db := testdb.Open(t, &model.User{})
	ctx := t.Context()
	repo := NewUserRepository(db)
	at := time.Now()
	rows := []model.User{
		{ID: "a", Username: "alpha", Nickname: "News", Role: model.RoleUser, Email: "a@example.test"},
		{ID: "b", Username: "news", Role: model.RoleUser, Email: "b@example.test", LastLoginAt: &at},
		{ID: "c", Username: "other", Role: model.RoleSystem, Email: "news@example.test"},
	}
	for i := range rows {
		require.NoError(t, repo.Create(ctx, &rows[i]))
	}
	filter := ListFilter{Keyword: catalogKeyword(db), Role: model.RoleUser, Sort: "last_login_at", Order: "desc", Limit: 2}
	total, err := repo.CountSearch(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	users, err := repo.Search(ctx, filter)
	require.NoError(t, err)
	require.Len(t, users, 2)
	require.Equal(t, "b", users[0].ID)
	require.Nil(t, users[1].LastLoginAt)
	filter.Sort = "username"
	filter.Order = "asc"
	users, err = repo.Search(ctx, filter)
	require.NoError(t, err)
	require.Len(t, users, 2)
	require.Equal(t, "a", users[0].ID)
	count, err := repo.CountByRole(ctx, model.RoleSystem)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}
