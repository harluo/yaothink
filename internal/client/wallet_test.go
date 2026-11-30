package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goexl/id"
	"github.com/goexl/log"
	"github.com/harluo/di"
	"github.com/harluo/yaothink/internal/client/internal/wallet"
	"github.com/harluo/yaothink/internal/config"
	"github.com/harluo/yaothink/internal/core"
	"github.com/harluo/yaothink/internal/kernel"
)

var errWalletTestID = errors.New("测试用的标识生成失败")

// 固定生成同一个标识，同时作为生成器和值，便于校验请求和结果使用同一个标识。
type walletTestID struct {
	value uint64
	err   error
}

// 返回固定标识或预设错误。
func (i walletTestID) Next() (id.Value, error) {
	if i.err != nil {
		return nil, i.err
	}
	return i, nil
}

// 从数字构造标识。
func (i walletTestID) Parse(from uint64) id.Value {
	return walletTestID{value: from}
}

// 返回标识的十进制表示。
func (i walletTestID) String() string {
	return strconv.FormatUint(i.value, 10)
}

// 返回零时间。
func (i walletTestID) Time() time.Time {
	return time.Time{}
}

// 返回标识的数值。
func (i walletTestID) Get() uint64 {
	return i.value
}

// 验证钱包计费的请求格式、结果和错误处理。
func TestWalletUsageToken(t *testing.T) {
	const (
		prefix     = "/custom/wallet/"
		endpoint   = "/custom/wallet/usages/tokens"
		requestID  = 18446744073709551615
		account    = 9007199254740993
		module     = 9223372036854775808
		model      = "wallet-test-model"
		successRsp = `{"success":true,"status":3}`
	)
	regular := [4]uint32{11, 0, 33, 0}
	for _, test := range []struct {
		name       string
		tokens     [4]uint32
		statusCode int
		body       string
		want       *core.BillingResult
		wantError  bool
		idError    error
	}{
		{
			name: "计费成功", tokens: regular, statusCode: http.StatusOK, body: successRsp,
			want: &core.BillingResult{
				Id: requestID, Success: true, Status: kernel.BalanceStatusBalanceCovered,
			},
		},
		{
			name: "显式业务失败", tokens: [4]uint32{0, 22, 0, 44}, statusCode: http.StatusOK,
			body: `{"success":false,"status":2}`,
			want: &core.BillingResult{Id: requestID, Status: kernel.BalanceStatusSubcriptionError},
		},
		{name: "用量全零", statusCode: http.StatusOK, body: successRsp},
		{
			name: "生成标识失败", tokens: regular, statusCode: http.StatusOK,
			body: successRsp, idError: errWalletTestID,
		},
		{
			name: "非成功状态码", tokens: regular, statusCode: http.StatusServiceUnavailable,
			body: successRsp, wantError: true,
		},
		{name: "空成功响应", tokens: regular, statusCode: http.StatusOK, wantError: true},
		{
			name: "缺失成功字段按业务失败处理", tokens: regular, statusCode: http.StatusOK,
			body: `{"status":2}`,
			want: &core.BillingResult{Id: requestID, Status: kernel.BalanceStatusSubcriptionError},
		},
		{name: "无效响应", tokens: regular, statusCode: http.StatusOK, body: `{"success":`, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				requests.Add(1)
				checkWalletTokenRequest(t, req, endpoint, map[string]any{
					"requestId":          "18446744073709551615",
					"account":            "9007199254740993",
					"module":             "9223372036854775808",
					"subscriptionId":     "0",
					"model":              model,
					"tokenInput":         float64(test.tokens[0]),
					"tokenCompletion":    float64(test.tokens[1]),
					"tokenCacheRead":     float64(test.tokens[2]),
					"tokenCacheCreation": float64(test.tokens[3]),
				})
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.statusCode)
				_, _ = io.WriteString(w, test.body)
			}))
			t.Cleanup(server.Close)

			settings := walletTestSettings(t, server.Listener.Addr().String(), prefix)
			wallet := newWalletForTest(t, newWallet, wallet.NewUsage, settings, walletTestID{value: requestID, err: test.idError})
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			got, err := wallet.Usage.Token(ctx, account, module, model,
				test.tokens[0], test.tokens[1], test.tokens[2], test.tokens[3])
			wantError := test.wantError || test.idError != nil
			switch {
			case test.idError != nil && !errors.Is(err, test.idError):
				t.Errorf("标识生成错误：得到 %v；期望 %v", err, test.idError)
			case wantError && err == nil:
				t.Errorf("期望返回错误，实际结果为 %+v", got)
			case wantError && got != nil:
				t.Errorf("返回错误时不应有计费结果：得到 %+v，错误为 %v", got, err)
			case !wantError && err != nil:
				t.Errorf("不应返回错误：%v", err)
			case !wantError && !reflect.DeepEqual(got, test.want):
				t.Errorf("计费结果：得到 %+v；期望 %+v", got, test.want)
			}

			wantRequests := int32(1)
			if test.tokens == [4]uint32{} || test.idError != nil {
				wantRequests = 0
			}
			if count := requests.Load(); count != wantRequests {
				t.Errorf("请求次数：得到 %d；期望 %d", count, wantRequests)
			}
		})
	}
}

func newWalletForTest[C any](
	t *testing.T,
	constructor func(*wallet.Usage) *Wallet,
	usageConstructor func(*config.Wallet, C, id.Generator, log.Logger) *wallet.Usage,
	settings *config.Wallet,
	generator id.Generator,
) *Wallet {
	t.Helper()
	var wallet *Wallet
	// 从构造函数推断客户端类型，避免同时导入两个同名的包。
	err := di.New().Instance().Get(func(client C) {
		usage := usageConstructor(settings, client, generator, log.New().Error().Apply())
		wallet = constructor(usage)
	}).Build().Inject()
	if err != nil {
		t.Fatalf("无法注入钱包测试客户端：%v", err)
	}
	return wallet
}

func walletTestSettings(t *testing.T, address, prefix string) *config.Wallet {
	t.Helper()
	hostname, portString, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portString)
	if err != nil {
		t.Fatal(err)
	}

	return &config.Wallet{Hostname: hostname, Port: port, Prefix: prefix}
}

func checkWalletTokenRequest(t *testing.T, req *http.Request, endpoint string, want map[string]any) {
	t.Helper()
	if req.Method != http.MethodPost || req.URL.RequestURI() != endpoint {
		t.Errorf("请求路由：得到 %s %s；期望 %s %s", req.Method, req.URL.RequestURI(), http.MethodPost, endpoint)
	}
	contentType := req.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Errorf("请求内容类型：得到 %q；期望 application/json", contentType)
	}

	body, err := io.ReadAll(req.Body)
	var got map[string]any
	if err != nil {
		t.Errorf("无法读取请求体：%v", err)
	} else if err = json.Unmarshal(body, &got); err != nil {
		t.Errorf("无法解析请求体：%v，请求体为 %q", err, body)
	} else if !reflect.DeepEqual(got, want) {
		t.Errorf("请求字段或类型不符：得到 %s；期望 %#v", body, want)
	}
}
