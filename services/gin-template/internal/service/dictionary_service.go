package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrDictNotFound  = errors.New("dictionary not found")
	ErrDictExists    = errors.New("dictionary code exists")
	ErrDictReadOnly  = errors.New("built-in dictionary is read-only")
	ErrDictInvalid   = errors.New("dictionary invalid")
	ErrDictItemDup   = errors.New("dictionary item value exists")
	ErrDictItemMiss  = errors.New("dictionary item not found")
)

var dictCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{1,63}$`)

// DictionaryService 数据字典服务
type DictionaryService interface {
	ListTypes(ctx context.Context, req *dto.ListDictTypesRequest) (*dto.ListDictTypesResponse, error)
	CreateType(ctx context.Context, req *dto.CreateDictTypeRequest) (*dto.DictTypeResponse, error)
	UpdateType(ctx context.Context, id string, req *dto.UpdateDictTypeRequest) (*dto.DictTypeResponse, error)
	DeleteType(ctx context.Context, id string) error

	ListItems(ctx context.Context, req *dto.ListDictItemsRequest) (*dto.ListDictItemsResponse, error)
	CreateItem(ctx context.Context, req *dto.CreateDictItemRequest) (*dto.DictItemResponse, error)
	UpdateItem(ctx context.Context, id string, req *dto.UpdateDictItemRequest) (*dto.DictItemResponse, error)
	DeleteItem(ctx context.Context, id string) error
	PublicDict(ctx context.Context, code string) (*dto.PublicDictResponse, error)
}

type dictionaryService struct {
	repo repository.DictionaryRepository
}

// NewDictionaryService 创建数据字典服务实例
func NewDictionaryService(repo repository.DictionaryRepository) DictionaryService {
	return &dictionaryService{repo: repo}
}

func (s *dictionaryService) ListTypes(ctx context.Context, req *dto.ListDictTypesRequest) (*dto.ListDictTypesResponse, error) {
	types, err := s.repo.ListTypes(ctx, req.Keyword)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountItems(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*dto.DictTypeResponse, len(types))
	for i, dictType := range types {
		items[i] = toDictTypeResponse(dictType, counts[dictType.Code])
	}
	return &dto.ListDictTypesResponse{List: items}, nil
}

func (s *dictionaryService) CreateType(ctx context.Context, req *dto.CreateDictTypeRequest) (*dto.DictTypeResponse, error) {
	code := strings.TrimSpace(strings.ToLower(req.Code))
	if !dictCodePattern.MatchString(code) {
		return nil, fmt.Errorf("%w: 编码需以小写字母开头，仅含小写字母/数字/下划线/点，2-64 位", ErrDictInvalid)
	}
	if existing, err := s.repo.GetTypeByCode(ctx, code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, ErrDictExists
	}
	dictType := &model.DictType{
		ID:        uuid.NewString(),
		Code:      code,
		Name:      strings.TrimSpace(req.Name),
		Remark:    strings.TrimSpace(req.Remark),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateType(ctx, dictType); err != nil {
		return nil, err
	}
	return toDictTypeResponse(dictType, 0), nil
}

func (s *dictionaryService) UpdateType(ctx context.Context, id string, req *dto.UpdateDictTypeRequest) (*dto.DictTypeResponse, error) {
	dictType, err := s.repo.GetTypeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if dictType == nil {
		return nil, ErrDictNotFound
	}
	if req.Name != nil {
		dictType.Name = strings.TrimSpace(*req.Name)
	}
	if req.Remark != nil {
		dictType.Remark = strings.TrimSpace(*req.Remark)
	}
	if dictType.Name == "" {
		return nil, fmt.Errorf("%w: 字典名称不能为空", ErrDictInvalid)
	}
	dictType.UpdatedAt = time.Now()
	if err := s.repo.UpdateType(ctx, dictType); err != nil {
		return nil, err
	}
	counts, err := s.repo.CountItems(ctx)
	if err != nil {
		return nil, err
	}
	return toDictTypeResponse(dictType, counts[dictType.Code]), nil
}

func (s *dictionaryService) DeleteType(ctx context.Context, id string) error {
	dictType, err := s.repo.GetTypeByID(ctx, id)
	if err != nil {
		return err
	}
	if dictType == nil {
		return ErrDictNotFound
	}
	if dictType.IsSystem {
		return ErrDictReadOnly
	}
	return s.repo.DeleteType(ctx, id)
}

func (s *dictionaryService) ListItems(ctx context.Context, req *dto.ListDictItemsRequest) (*dto.ListDictItemsResponse, error) {
	dictType, err := s.repo.GetTypeByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if dictType == nil {
		return nil, ErrDictNotFound
	}
	items, err := s.repo.ListItems(ctx, req.Code, req.Keyword, req.Status)
	if err != nil {
		return nil, err
	}
	out := make([]*dto.DictItemResponse, len(items))
	for i, item := range items {
		out[i] = toDictItemResponse(item)
	}
	return &dto.ListDictItemsResponse{Code: dictType.Code, Name: dictType.Name, List: out}, nil
}

func (s *dictionaryService) CreateItem(ctx context.Context, req *dto.CreateDictItemRequest) (*dto.DictItemResponse, error) {
	dictType, err := s.repo.GetTypeByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if dictType == nil {
		return nil, ErrDictNotFound
	}
	value := strings.TrimSpace(req.Value)
	if existing, err := s.repo.FindItemByValue(ctx, dictType.Code, value, ""); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, ErrDictItemDup
	}

	status := req.Status
	if status == "" {
		status = model.DictStatusEnabled
	}
	item := &model.DictItem{
		ID:        uuid.NewString(),
		DictCode:  dictType.Code,
		Label:     strings.TrimSpace(req.Label),
		Value:     value,
		Sort:      req.Sort,
		Status:    status,
		Color:     strings.TrimSpace(req.Color),
		Remark:    strings.TrimSpace(req.Remark),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateItem(ctx, item); err != nil {
		return nil, err
	}
	return toDictItemResponse(item), nil
}

func (s *dictionaryService) UpdateItem(ctx context.Context, id string, req *dto.UpdateDictItemRequest) (*dto.DictItemResponse, error) {
	item, err := s.repo.GetItem(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrDictItemMiss
	}
	if req.Label != nil {
		item.Label = strings.TrimSpace(*req.Label)
	}
	if req.Value != nil {
		value := strings.TrimSpace(*req.Value)
		if value != item.Value {
			if existing, err := s.repo.FindItemByValue(ctx, item.DictCode, value, item.ID); err != nil {
				return nil, err
			} else if existing != nil {
				return nil, ErrDictItemDup
			}
			item.Value = value
		}
	}
	if req.Sort != nil {
		item.Sort = *req.Sort
	}
	if req.Status != nil {
		item.Status = *req.Status
	}
	if req.Color != nil {
		item.Color = strings.TrimSpace(*req.Color)
	}
	if req.Remark != nil {
		item.Remark = strings.TrimSpace(*req.Remark)
	}
	if item.Label == "" || item.Value == "" {
		return nil, fmt.Errorf("%w: 名称与值不能为空", ErrDictInvalid)
	}
	item.UpdatedAt = time.Now()
	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return nil, err
	}
	return toDictItemResponse(item), nil
}

func (s *dictionaryService) DeleteItem(ctx context.Context, id string) error {
	item, err := s.repo.GetItem(ctx, id)
	if err != nil {
		return err
	}
	if item == nil {
		return ErrDictItemMiss
	}
	return s.repo.DeleteItem(ctx, id)
}

func (s *dictionaryService) PublicDict(ctx context.Context, code string) (*dto.PublicDictResponse, error) {
	dictType, err := s.repo.GetTypeByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if dictType == nil {
		return nil, ErrDictNotFound
	}
	items, err := s.repo.ListItems(ctx, code, "", model.DictStatusEnabled)
	if err != nil {
		return nil, err
	}
	entries := make([]dto.PublicDictEntry, len(items))
	for i, item := range items {
		entries[i] = dto.PublicDictEntry{Label: item.Label, Value: item.Value, Color: item.Color}
	}
	return &dto.PublicDictResponse{Code: dictType.Code, Name: dictType.Name, Items: entries}, nil
}

func toDictTypeResponse(dictType *model.DictType, itemCount int64) *dto.DictTypeResponse {
	return &dto.DictTypeResponse{
		ID:        dictType.ID,
		Code:      dictType.Code,
		Name:      dictType.Name,
		Remark:    dictType.Remark,
		IsSystem:  dictType.IsSystem,
		ItemCount: itemCount,
		CreatedAt: dictType.CreatedAt.Format(time.RFC3339),
		UpdatedAt: dictType.UpdatedAt.Format(time.RFC3339),
	}
}

func toDictItemResponse(item *model.DictItem) *dto.DictItemResponse {
	return &dto.DictItemResponse{
		ID:        item.ID,
		DictCode:  item.DictCode,
		Label:     item.Label,
		Value:     item.Value,
		Sort:      item.Sort,
		Status:    item.Status,
		Color:     item.Color,
		Remark:    item.Remark,
		CreatedAt: item.CreatedAt.Format(time.RFC3339),
		UpdatedAt: item.UpdatedAt.Format(time.RFC3339),
	}
}
