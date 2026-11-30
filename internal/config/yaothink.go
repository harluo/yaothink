package config

// 组件配置分组。
type Yaothink struct {
	Rate   *Rate   `default:"{}" json:"rate,omitempty" validate:"required"`
	Wallet *Wallet `default:"{}" json:"wallet,omitempty" validate:"required"`
}

func newYaothink(wrapper *Wrapper) *Yaothink {
	return &wrapper.Yaothink
}
