package sysin

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 全文搜索输入
type SearchInp struct {
	Q         string  `json:"q" v:"required|length:1,100#搜索关键词不能为空|搜索关键词长度在1-100字符之间" dc:"搜索关键词"`
	Page      int     `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit     int     `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Category  string  `json:"category" dc:"分类筛选"`
	Type      string  `json:"type" v:"in:,video,software,document,article,file#资源类型无效" dc:"类型筛选"`
	PriceMin  float64 `json:"price_min" v:"min:0#最低价格不能小于0" dc:"最低价格"`
	PriceMax  float64 `json:"price_max" v:"min:0#最高价格不能小于0" dc:"最高价格"`
	Rating    float64 `json:"rating" v:"between:1,5#评分范围1-5" dc:"最低评分"`
	SortBy    string  `json:"sort_by" v:"in:relevance,latest,popular,price,rating#排序方式无效" dc:"排序方式"`
	SortOrder string  `json:"sort_order" v:"in:asc,desc#排序顺序无效" dc:"排序顺序"`
	Author    string  `json:"author" dc:"作者筛选"`
	Tags      string  `json:"tags" dc:"标签筛选"`
	DateRange string  `json:"date_range" v:"in:,today,week,month,year#时间范围无效" dc:"时间范围"`
}

func (in *SearchInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.SortBy == "" {
		in.SortBy = "relevance"
	}
	if in.SortOrder == "" {
		in.SortOrder = "desc"
	}

	// 验证价格范围
	if in.PriceMax > 0 && in.PriceMin > in.PriceMax {
		return gerror.New("最低价格不能大于最高价格")
	}

	// 清理关键词
	in.Q = strings.TrimSpace(in.Q)

	return g.Validator().Data(in).Run(gctx.New())
}

// 搜索建议输入
type SuggestionsInp struct {
	Q     string `json:"q" v:"required|length:1,50#关键词前缀不能为空|关键词前缀长度在1-50字符之间" dc:"关键词前缀"`
	Limit int    `json:"limit" v:"between:1,20#建议数量在1-20之间" dc:"建议数量"`
	Type  string `json:"type" v:"in:all,keyword,category,author,tag#建议类型无效" dc:"建议类型"`
}

func (in *SuggestionsInp) Filter(ctx g.Ctx) error {
	if in.Limit <= 0 {
		in.Limit = 10
	}
	if in.Type == "" {
		in.Type = "all"
	}

	in.Q = strings.TrimSpace(in.Q)
	return g.Validator().Data(in).Run(gctx.New())
}

// 热门搜索输入
type TrendingSearchInp struct {
	Period   string `json:"period" v:"in:day,week,month,year#时间范围无效" dc:"时间范围"`
	Limit    int    `json:"limit" v:"between:1,50#数量限制在1-50之间" dc:"数量限制"`
	Category string `json:"category" dc:"分类筛选"`
}

func (in *TrendingSearchInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "week"
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 搜索历史输入
type SearchHistoryInp struct {
	Limit int `json:"limit" v:"between:1,100#历史记录数量在1-100之间" dc:"历史记录数量"`
}

func (in *SearchHistoryInp) Filter(ctx g.Ctx) error {
	if in.Limit <= 0 {
		in.Limit = 20
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 保存搜索输入
type SaveSearchInp struct {
	Keyword     string `json:"keyword" v:"required|length:1,100#搜索关键词不能为空|搜索关键词长度在1-100字符之间" dc:"搜索关键词"`
	ResultCount int    `json:"result_count" v:"min:0#搜索结果数量不能小于0" dc:"搜索结果数量"`
}

func (in *SaveSearchInp) Filter(ctx g.Ctx) error {
	in.Keyword = strings.TrimSpace(in.Keyword)
	return g.Validator().Data(in).Run(gctx.New())
}

// 清除搜索历史输入
type ClearHistoryInp struct {
	Keyword string `json:"keyword" v:"max:100#关键词长度不能超过100字符" dc:"要删除的特定关键词"`
}

func (in *ClearHistoryInp) Filter(ctx g.Ctx) error {
	in.Keyword = strings.TrimSpace(in.Keyword)
	return g.Validator().Data(in).Run(gctx.New())
}
