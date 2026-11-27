package internal

import "gitea.com/wallety/protocol/core/api"

// 钱包计费响应；区分显式计费失败和服务未返回计费结果。
type TokenCallRsp struct {
	Success *bool             `json:"success"`
	Status  api.BalanceStatus `json:"balanceStatus"`
}
