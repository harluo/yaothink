package wallet

import (
	"github.com/harluo/di"
	_ "github.com/harluo/http"
)

func init() {
	di.New().Instance().Put(NewUsage).Build().Apply()
}
