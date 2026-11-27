package config

// 钱包客户端配置。
type Wallet struct {
	Hostname string `default:"wallet-server.service" json:"hostname,omitempty" validate:"hostname_rfc1123|ip"`
	Port     int    `default:"80" json:"port,omitempty" validate:"gte=1,lte=65535"`
	Prefix   string `default:"/api/private" json:"prefix,omitempty" validate:"required,startswith=/"`
}

func newWallet(yaothink *Yaothink) *Wallet {
	return yaothink.Wallet
}
