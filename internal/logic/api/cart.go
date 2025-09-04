package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sCart struct{}

func init() {
	service.RegisterCart(NewCart())
}

func NewCart() *sCart {
	return &sCart{}
}

// GetCartList 获取购物车列表
func (s *sCart) GetCartList(ctx context.Context) (*sysout.CartListModel, error) {
	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 查询购物车项
	var cartItems []*entity.CartItem
	err := g.DB().Model("cart_items").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Order("created_at DESC").
		Scan(&cartItems)
	if err != nil {
		return nil, gerror.Newf("查询购物车失败: %v", err)
	}

	// 转换为输出模型并加载资源信息
	items := make([]*sysout.CartItemModel, len(cartItems))
	totalPrice := 0.0

	for i, cartItem := range cartItems {
		items[i] = sysout.ConvertToCartItemModel(cartItem)

		// 查询资源信息
		var resource *entity.Resource
		err = g.DB().Model("resources").Where("id = ?", cartItem.ResourceId).Scan(&resource)
		if err == nil && resource != nil {
			items[i].Resource = sysout.ConvertToResourceModel(resource)
			items[i].Price = resource.Price
			items[i].TotalPrice = resource.Price * float64(cartItem.Quantity)
			totalPrice += items[i].TotalPrice
		}
	}

	return &sysout.CartListModel{
		Items:      items,
		TotalCount: len(items),
		TotalPrice: totalPrice,
	}, nil
}

// AddToCart 添加到购物车
func (s *sCart) AddToCart(ctx context.Context, in *sysin.AddToCartInp) (*sysout.CartItemModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 检查资源是否存在
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.ResourceId).Scan(&resource)
	if err != nil {
		return nil, gerror.Newf("查询资源失败: %v", err)
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
	}

	// 检查是否已在购物车中
	var existingItem *entity.CartItem
	err = g.DB().Model("cart_items").
		Where("user_id = ? AND resource_id = ? AND deleted_at IS NULL", userId, in.ResourceId).
		Scan(&existingItem)
	if err != nil {
		return nil, gerror.Newf("检查购物车项失败: %v", err)
	}

	if existingItem != nil {
		// 更新数量
		_, err = g.DB().Model("cart_items").
			Where("id = ?", existingItem.Id).
			Data(g.Map{
				"quantity": existingItem.Quantity + in.Quantity,
			}).
			Update()
		if err != nil {
			return nil, gerror.Newf("更新购物车项失败: %v", err)
		}

		existingItem.Quantity += in.Quantity
		model := sysout.ConvertToCartItemModel(existingItem)
		model.Resource = sysout.ConvertToResourceModel(resource)
		model.Price = resource.Price
		model.TotalPrice = resource.Price * float64(existingItem.Quantity)

		return model, nil
	} else {
		// 添加新项
		cartItem := &entity.CartItem{
			UserId:     userId,
			ResourceId: int64(in.ResourceId),
			Quantity:   in.Quantity,
			Price:      resource.Price,
		}

		result, err := g.DB().Model("cart_items").Data(cartItem).Insert()
		if err != nil {
			return nil, gerror.Newf("添加到购物车失败: %v", err)
		}

		cartItemId, _ := result.LastInsertId()
		cartItem.Id = cartItemId

		model := sysout.ConvertToCartItemModel(cartItem)
		model.Resource = sysout.ConvertToResourceModel(resource)
		model.Price = resource.Price
		model.TotalPrice = resource.Price * float64(cartItem.Quantity)

		return model, nil
	}
}

// UpdateCartItem 更新购物车项
func (s *sCart) UpdateCartItem(ctx context.Context, in *sysin.UpdateCartItemInp) (*sysout.CartItemModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 查询购物车项
	var cartItem *entity.CartItem
	err := g.DB().Model("cart_items").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.Id, userId).
		Scan(&cartItem)
	if err != nil {
		return nil, gerror.Newf("查询购物车项失败: %v", err)
	}
	if cartItem == nil {
		return nil, gerror.New("购物车项不存在")
	}

	// 更新数量
	_, err = g.DB().Model("cart_items").
		Where("id = ?", in.Id).
		Data(g.Map{
			"quantity": in.Quantity,
		}).
		Update()
	if err != nil {
		return nil, gerror.Newf("更新购物车项失败: %v", err)
	}

	cartItem.Quantity = in.Quantity

	// 查询资源信息
	var resource *entity.Resource
	g.DB().Model("resources").Where("id = ?", cartItem.ResourceId).Scan(&resource)

	model := sysout.ConvertToCartItemModel(cartItem)
	if resource != nil {
		model.Resource = sysout.ConvertToResourceModel(resource)
		model.Price = resource.Price
		model.TotalPrice = resource.Price * float64(cartItem.Quantity)
	}

	return model, nil
}

// RemoveCartItem 删除购物车项
func (s *sCart) RemoveCartItem(ctx context.Context, in *sysin.RemoveCartItemInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 软删除购物车项
	_, err := g.DB().Model("cart_items").
		Where("id = ? AND user_id = ?", in.Id, userId).
		Data(g.Map{
			"deleted_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("删除购物车项失败: %v", err)
	}

	return nil
}

// ClearCart 清空购物车
func (s *sCart) ClearCart(ctx context.Context) error {
	// 获取当前用户ID
	userId := gconv.Int(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 软删除所有购物车项
	_, err := g.DB().Model("cart_items").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Data(g.Map{
			"deleted_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("清空购物车失败: %v", err)
	}

	return nil
}
