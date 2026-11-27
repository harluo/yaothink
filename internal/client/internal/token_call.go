package internal

import "gitea.com/wallety/protocol/core/api"

// 钱包令牌用量上报请求；标识符以十进制字符串传输。
type TokenCallReq struct {
	Request      uint64 `json:"requestId,string"`
	Account      uint64 `json:"account,string"`
	Model        string `json:"model"`
	Inputs       uint32 `json:"tokenInput"`
	Completions  uint32 `json:"tokenCompletion"`
	Reads        uint32 `json:"tokenCacheRead"`
	Creations    uint32 `json:"tokenCacheCreation"`
	Module       uint64 `json:"module,string"`
	Subscription uint64 `json:"subscriptionId,string"`
}

// 钱包计费响应；区分显式计费失败和服务未返回计费结果。
type TokenCallRsp struct {
	Success *bool             `json:"success"`
	Status  api.BalanceStatus `json:"balanceStatus"`
}
