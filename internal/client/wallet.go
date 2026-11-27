package client

import "github.com/harluo/yaothink/internal/client/internal/wallet"

// 钱包计费客户端。
type Wallet struct {
	Usage *wallet.Usage
}

func newWallet(usage *wallet.Usage) *Wallet {
	return &Wallet{
		Usage: usage,
	}
}
