package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestPublicDictionaryReflectsEditsAndDeletion(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t, &model.DictType{}, &model.DictItem{})
	s := NewDictionaryService(repository.NewDictionaryRepository(db))
	_, err := s.CreateType(ctx, &dto.CreateDictTypeRequest{Code: "1bad"})
	require.ErrorIs(t, err, ErrDictInvalid)
	kind, err := s.CreateType(ctx, &dto.CreateDictTypeRequest{Code: " Feedback_Type ", Name: "反馈类型"})
	require.NoError(t, err)
	require.Equal(t, "feedback_type", kind.Code)
	_, err = s.CreateType(ctx, &dto.CreateDictTypeRequest{Code: kind.Code, Name: "重复"})
	require.ErrorIs(t, err, ErrDictExists)
	add := func(label, value, status string) (*dto.DictItemResponse, error) {
		return s.CreateItem(ctx, &dto.CreateDictItemRequest{Code: kind.Code, Label: label, Value: value, Status: status, Sort: 10})
	}
	visible, err := add("功能建议", "idea", "")
	require.NoError(t, err)
	require.Equal(t, model.DictStatusEnabled, visible.Status)
	_, err = add("重复值", " idea ", "")
	require.ErrorIs(t, err, ErrDictItemDup)
	hidden, err := add("其他", "other", model.DictStatusDisabled)
	require.NoError(t, err)
	public, err := s.PublicDict(ctx, kind.Code)
	require.NoError(t, err)
	require.Equal(t, []dto.PublicDictEntry{{Label: "功能建议", Value: "idea"}}, public.Items)
	_, err = s.UpdateItem(ctx, hidden.ID, &dto.UpdateDictItemRequest{Value: field("idea")})
	require.ErrorIs(t, err, ErrDictItemDup)
	_, err = s.UpdateItem(ctx, hidden.ID, &dto.UpdateDictItemRequest{Label: field(" ")})
	require.ErrorIs(t, err, ErrDictInvalid)
	changed, err := s.UpdateItem(ctx, hidden.ID, &dto.UpdateDictItemRequest{
		Label: field(" 产品体验 "), Value: field(" product "), Status: field(model.DictStatusEnabled), Sort: field(1), Color: field("green"), Remark: field("备注"),
	})
	require.NoError(t, err)
	require.Equal(t, "产品体验", changed.Label)
	_, err = s.UpdateType(ctx, kind.ID, &dto.UpdateDictTypeRequest{Name: field(" ")})
	require.ErrorIs(t, err, ErrDictInvalid)
	kind, err = s.UpdateType(ctx, kind.ID, &dto.UpdateDictTypeRequest{Name: field("反馈分类"), Remark: field(" 更新 ")})
	require.NoError(t, err)
	require.EqualValues(t, 2, kind.ItemCount)
	types, err := s.ListTypes(ctx, &dto.ListDictTypesRequest{})
	require.NoError(t, err)
	require.Len(t, types.List, 1)
	require.Equal(t, "更新", types.List[0].Remark)
	items, err := s.ListItems(ctx, &dto.ListDictItemsRequest{Code: kind.Code, Status: model.DictStatusEnabled})
	require.NoError(t, err)
	require.Len(t, items.List, 2)
	require.Equal(t, hidden.ID, items.List[0].ID)
	public, err = s.PublicDict(ctx, kind.Code)
	require.NoError(t, err)
	require.Equal(t, "反馈分类", public.Name)
	require.Len(t, public.Items, 2)
	require.Equal(t, dto.PublicDictEntry{Label: "产品体验", Value: "product", Color: "green"}, public.Items[0])
	require.NoError(t, s.DeleteItem(ctx, visible.ID))
	require.ErrorIs(t, s.DeleteItem(ctx, visible.ID), ErrDictItemMiss)
	_, err = s.UpdateItem(ctx, visible.ID, &dto.UpdateDictItemRequest{})
	require.ErrorIs(t, err, ErrDictItemMiss)
	require.NoError(t, s.DeleteType(ctx, kind.ID))
	require.ErrorIs(t, s.DeleteType(ctx, kind.ID), ErrDictNotFound)
	_, err = s.PublicDict(ctx, kind.Code)
	require.ErrorIs(t, err, ErrDictNotFound)
	_, err = s.ListItems(ctx, &dto.ListDictItemsRequest{Code: kind.Code})
	require.ErrorIs(t, err, ErrDictNotFound)
	_, err = add("孤立项", "unknown", "")
	require.ErrorIs(t, err, ErrDictNotFound)
	var count int64
	require.NoError(t, db.Model(&model.DictItem{}).Where("dict_code = ?", kind.Code).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, db.Create(&model.DictType{ID: "system", Code: "builtin", Name: "内置字典", IsSystem: true}).Error)
	require.ErrorIs(t, s.DeleteType(ctx, "system"), ErrDictReadOnly)
}

func TestPlacementOnlyShowsEnabledAssets(t *testing.T) {
	db := testdb.Open(t, &model.SiteAsset{})
	s := NewSiteAssetService(repository.NewSiteAssetRepository(db))
	ctx := t.Context()
	const slot = "home_banner"
	empty, err := s.GetPlacement(ctx, slot)
	require.NoError(t, err)
	require.Equal(t, &dto.SitePlacementResponse{Position: slot, Banner: []*dto.SiteAssetResponse{}, UG: []*dto.SiteAssetResponse{}}, empty)
	banner, err := s.Create(ctx, &dto.CreateSiteAssetRequest{
		Position: slot, Type: model.SiteAssetTypeBanner, Title: " 春季 ", Images: []string{" a.png ", "", "a.png", "b.png"}, Link: "ignored",
	})
	require.NoError(t, err)
	require.Equal(t, "a.png", banner.Image)
	require.Equal(t, []string{"a.png", "b.png"}, banner.Images)
	require.Empty(t, banner.Link)
	ug, err := s.Create(ctx, &dto.CreateSiteAssetRequest{Position: slot, Type: model.SiteAssetTypeUG, Title: "活动", Image: "card.png", Status: model.SiteAssetStatusDisabled})
	require.NoError(t, err)
	list, err := s.List(ctx, &dto.ListSiteAssetsRequest{Position: slot, Type: model.SiteAssetTypeUG, Status: model.SiteAssetStatusDisabled})
	require.NoError(t, err)
	require.EqualValues(t, 1, list.Total)
	require.EqualValues(t, 1, list.UGCount)
	require.EqualValues(t, 1, list.BannerCount)
	require.Equal(t, 50, list.PageSize)
	result, err := s.GetPlacement(ctx, slot)
	require.NoError(t, err)
	require.Len(t, result.Banner, 1)
	require.Empty(t, result.UG)
	_, err = s.Update(ctx, banner.ID, &dto.UpdateSiteAssetRequest{Images: field([]string{" "})})
	require.ErrorIs(t, err, ErrSiteAssetInvalid)
	_, err = s.Update(ctx, banner.ID, &dto.UpdateSiteAssetRequest{LinkType: field(model.SiteLinkTypeURL), Link: field("invalid")})
	require.ErrorIs(t, err, ErrSiteAssetInvalid)
	updated, err := s.Update(ctx, ug.ID, &dto.UpdateSiteAssetRequest{
		Title: field(" 入口 "), Description: field("活动详情"), Sort: field(3), Status: field(model.SiteAssetStatusEnabled),
		Images: field([]string{"new.png", "old.png"}), LinkType: field(model.SiteLinkTypeApp), Link: field("/event"),
	})
	require.NoError(t, err)
	require.Equal(t, "new.png", updated.Image)
	result, err = s.GetPlacement(ctx, slot)
	require.NoError(t, err)
	require.Len(t, result.UG, 1)
	require.Equal(t, "/event", result.UG[0].Link)
	moved, err := s.Update(ctx, ug.ID, &dto.UpdateSiteAssetRequest{Type: field(model.SiteAssetTypeBanner), Position: field("other"), Image: field("single.png"), LinkType: field(model.SiteLinkTypeNone)})
	require.NoError(t, err)
	require.Empty(t, moved.Link)
	require.Equal(t, "single.png", moved.Image)
	require.NoError(t, s.Delete(ctx, banner.ID))
	require.ErrorIs(t, s.Delete(ctx, banner.ID), ErrSiteAssetNotFound)
	_, err = s.Update(ctx, banner.ID, &dto.UpdateSiteAssetRequest{})
	require.ErrorIs(t, err, ErrSiteAssetNotFound)
	result, err = s.GetPlacement(ctx, slot)
	require.NoError(t, err)
	require.Equal(t, empty, result)
}

func TestPlacementRejectsIncompleteAssets(t *testing.T) {
	db := testdb.Open(t, &model.SiteAsset{})
	s := NewSiteAssetService(repository.NewSiteAssetRepository(db))
	_, err := s.GetPlacement(t.Context(), "Wrong Name")
	require.ErrorIs(t, err, ErrSiteAssetInvalid)
	for _, tc := range []struct {
		name   string
		change func(*dto.CreateSiteAssetRequest)
	}{
		{"position", func(r *dto.CreateSiteAssetRequest) { r.Position = "Wrong Name" }},
		{"type", func(r *dto.CreateSiteAssetRequest) { r.Type = "video" }},
		{"title", func(r *dto.CreateSiteAssetRequest) { r.Title = " " }},
		{"no images", func(r *dto.CreateSiteAssetRequest) { r.Image = "" }},
		{"eleven images", func(r *dto.CreateSiteAssetRequest) {
			for _, ch := range "abcdefghijk" {
				r.Images = append(r.Images, string(ch))
			}
		}},
		{"link type", func(r *dto.CreateSiteAssetRequest) { r.LinkType = "unknown" }},
		{"app route", func(r *dto.CreateSiteAssetRequest) { r.LinkType = model.SiteLinkTypeApp }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := &dto.CreateSiteAssetRequest{Position: "home", Title: "春季", Type: model.SiteAssetTypeBanner, Image: "cover.png"}
			tc.change(req)
			_, err := s.Create(t.Context(), req)
			require.ErrorIs(t, err, ErrSiteAssetInvalid)
		})
	}
	page, err := s.List(t.Context(), &dto.ListSiteAssetsRequest{})
	require.NoError(t, err)
	require.Zero(t, page.Total)
}
