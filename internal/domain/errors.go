package domain

import "errors"

var (
	ErrTileNotFound         = errors.New("瓦件不存在")
	ErrWorkerNotFound       = errors.New("人员不存在")
	ErrBatchNotFound        = errors.New("批次不存在")
	ErrBatchAlreadyClosed   = errors.New("批次已关闭")
	ErrTileInActiveBatch    = errors.New("瓦件已在其他未结束批次中")
	ErrInvalidProcessOrder  = errors.New("工序顺序不正确")
	ErrInvalidStep          = errors.New("无效的工序步骤")
	ErrInvalidResult        = errors.New("无效的结果，仅验收步骤允许失败")
	ErrBatchNotEmpty        = errors.New("批次内存在未验收合格的瓦件，不能关闭")
	ErrTileNotInBatch       = errors.New("瓦件不在该批次中")
	ErrInvalidRequest       = errors.New("请求数据无效")
)
