package internal

import "github.com/harluo/yaothink/internal/kernel"

// 钱包计费响应，区分显式计费失败和服务未返回计费结果。
type TokenCallRsp struct {
	Success bool             `json:"success"`
	Status kernel.BalanceStatus `json:"status"`
}
