package core

import (
	"github.com/harluo/yaothink/internal/kernel"
)

type BillingResult struct {
	Id      uint64            `json:"id,omitempty"`
	Success bool              `json:"success,omitempty"`
	Status  kernel.BalanceStatus `json:"status,omitempty"`
}
