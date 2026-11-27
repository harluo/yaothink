package config

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/harluo/config"
	"github.com/harluo/di"
)

func TestRateConfig(t *testing.T) {
	getter := setupConfigTest(t)
	wrapper, err := newWrapper(getter)
	rate := wrapper.Yaothink.Rate
	if err != nil || rate == nil || rate.Hostname != "rate-server.service" || rate.Port != 80 ||
		rate.Prefix != "/api/private" || rate.TTL != 24*time.Hour {
		t.Fatalf("默认汇率配置错误：%+v，%v", rate, err)
	}

	testInvalidEndpointConfig(t, getter, "rate")
}

func TestWalletConfig(t *testing.T) {
	getter := setupConfigTest(t)
	wrapper, err := newWrapper(getter)
	if err != nil {
		t.Fatal(err)
	}
	defaults := Wallet{Hostname: "wallet-server.service", Port: 80, Prefix: "/api/private"}
	if wallet := wrapper.Yaothink.Wallet; wallet == nil || *wallet != defaults {
		t.Fatalf("默认钱包配置错误：%+v", wallet)
	}

	writeConfigTest(t, `{"yaothink":{"wallet":{"hostname":"127.0.0.1","port":8080,"prefix":"/custom"}}}`)
	var group *Yaothink
	var wallet *Wallet
	if injectErr := di.New().Instance().Get(func(yaothink *Yaothink, injected *Wallet) {
		group, wallet = yaothink, injected
	}).Build().Inject(); injectErr != nil {
		t.Fatal(injectErr)
	}
	want := Wallet{Hostname: "127.0.0.1", Port: 8080, Prefix: "/custom"}
	if group == nil || wallet == nil || group.Wallet != wallet || *wallet != want {
		t.Fatalf("应注入覆盖后的钱包配置：%+v", wallet)
	}

	testInvalidEndpointConfig(t, getter, "wallet")
}

func setupConfigTest(t *testing.T) config.Getter {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("config", 0o700); err != nil {
		t.Fatal(err)
	}
	// 加载器会缓存发现的路径，各测试使用相同的相对路径。
	writeConfigTest(t, `{}`)

	var getter config.Getter
	if err := di.New().Instance().Get(func(injected config.Getter) {
		getter = injected
	}).Build().Inject(); err != nil {
		t.Fatal(err)
	}
	return getter
}

func writeConfigTest(t *testing.T, contents string) {
	t.Helper()
	if err := os.WriteFile("config/yaothink.jsonc", []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testInvalidEndpointConfig(t *testing.T, getter config.Getter, name string) {
	t.Helper()
	for _, invalid := range []struct {
		name, settings, field string
	}{
		{name: "主机名无效", settings: `"hostname":"bad host"`, field: "Hostname"},
		{name: "端口低于下限", settings: `"port":-1`, field: "Port"},
		{name: "端口超过上限", settings: `"port":65536`, field: "Port"},
		{name: "前缀不以斜杠开头", settings: `"prefix":"api/private"`, field: "Prefix"},
	} {
		t.Run(invalid.name, func(t *testing.T) {
			contents := `{"yaothink":{"` + name + `":{` + invalid.settings + `}}}`
			writeConfigTest(t, contents)
			_, validationErr := newWrapper(getter)
			if validationErr == nil || !strings.Contains(validationErr.Error(), invalid.field) {
				t.Fatalf("应拒绝无效的 %s：%v", invalid.field, validationErr)
			}
		})
	}
}
