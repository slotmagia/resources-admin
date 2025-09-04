package sysin

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 收藏列表查询输入
type FavoritesListInp struct {
	Page     int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit    int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Category string `json:"category" dc:"分类筛选"`
	Type     string `json:"type" dc:"资源类型筛选"`
	FolderId string `json:"folder_id" dc:"收藏夹分组ID"`
	SortBy   string `json:"sort_by" v:"in:latest,oldest,title,price#排序方式无效" dc:"排序方式"`
}

func (in *FavoritesListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.SortBy == "" {
		in.SortBy = "latest"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 添加收藏输入
type AddFavoriteInp struct {
	ResourceId int64  `json:"resource_id" v:"required|min:1#资源ID不能为空|资源ID无效" dc:"资源ID"`
	FolderId   *int64 `json:"folder_id" dc:"收藏夹分组ID"`
	Notes      string `json:"notes" v:"max:500#备注长度不能超过500字符" dc:"收藏备注"`
}

func (in *AddFavoriteInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 移除收藏输入
type RemoveFavoriteInp struct {
	FavoriteId int64 `json:"favorite_id" v:"required|min:1#收藏ID不能为空|收藏ID无效" dc:"收藏记录ID"`
}

func (in *RemoveFavoriteInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 批量操作收藏输入
type BatchFavoritesInp struct {
	Action      string  `json:"action" v:"required|in:add,remove,move#操作类型不能为空|操作类型无效" dc:"操作类型"`
	ResourceIds []int64 `json:"resource_ids" dc:"资源ID列表"`
	FavoriteIds []int64 `json:"favorite_ids" dc:"收藏记录ID列表"`
	FolderId    *int64  `json:"folder_id" dc:"目标收藏夹ID"`
}

func (in *BatchFavoritesInp) Filter(ctx g.Ctx) error {
	if in.Action == "add" && len(in.ResourceIds) == 0 {
		return gerror.New("添加操作需要提供资源ID列表")
	}
	if (in.Action == "remove" || in.Action == "move") && len(in.FavoriteIds) == 0 {
		return gerror.New("移除或移动操作需要提供收藏ID列表")
	}
	if (in.Action == "add" || in.Action == "move") && in.FolderId == nil {
		return gerror.New("添加或移动操作需要提供目标收藏夹ID")
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 更新收藏信息输入
type UpdateFavoriteInp struct {
	FavoriteId int64  `json:"favorite_id" v:"required|min:1#收藏ID不能为空|收藏ID无效" dc:"收藏记录ID"`
	FolderId   *int64 `json:"folder_id" dc:"新的收藏夹分组ID"`
	Notes      string `json:"notes" v:"max:500#备注长度不能超过500字符" dc:"新的备注"`
}

func (in *UpdateFavoriteInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 创建收藏夹分组输入
type CreateFolderInp struct {
	Name        string `json:"name" v:"required|length:1,50#分组名称不能为空|分组名称长度在1-50之间" dc:"分组名称"`
	Description string `json:"description" v:"max:200#描述长度不能超过200字符" dc:"分组描述"`
	Color       string `json:"color" v:"regex:^#[0-9A-Fa-f]{6}$#颜色格式不正确" dc:"分组颜色"`
}

func (in *CreateFolderInp) Filter(ctx g.Ctx) error {
	if in.Color == "" {
		in.Color = "#6B7280" // 默认颜色
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 更新收藏夹分组输入
type UpdateFolderInp struct {
	FolderId    int64  `json:"folder_id" v:"required|min:1#分组ID不能为空|分组ID无效" dc:"收藏夹分组ID"`
	Name        string `json:"name" v:"length:1,50#分组名称长度在1-50之间" dc:"新名称"`
	Description string `json:"description" v:"max:200#描述长度不能超过200字符" dc:"新描述"`
	Color       string `json:"color" v:"regex:^#[0-9A-Fa-f]{6}$#颜色格式不正确" dc:"新颜色"`
}

func (in *UpdateFolderInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 删除收藏夹分组输入
type DeleteFolderInp struct {
	FolderId int64 `json:"folder_id" v:"required|min:1#分组ID不能为空|分组ID无效" dc:"收藏夹分组ID"`
}

func (in *DeleteFolderInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 检查收藏状态输入
type CheckFavoritesInp struct {
	ResourceIds string `json:"resource_ids" v:"required#资源ID列表不能为空" dc:"资源ID列表，用逗号分隔"`
}

func (in *CheckFavoritesInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
