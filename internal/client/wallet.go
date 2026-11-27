package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"path"
	"strconv"
	"time"

	"github.com/goexl/gox"
	"github.com/goexl/gox/field"
	"github.com/goexl/http"
	"github.com/goexl/id"
	"github.com/goexl/log"
	"github.com/harluo/yaothink/internal/client/internal"
	"github.com/harluo/yaothink/internal/config"
	"github.com/harluo/yaothink/internal/core"
)

var (
	errWalletHTTPStatus   = errors.New("钱包服务返回非成功状态")
	errBillingUnconfirmed = errors.New("钱包服务未确认计费结果")
)

// 钱包计费客户端。
type Wallet struct {
	config *config.Wallet
	client *http.Client
	id     id.Generator
	logger log.Logger
}

func newWallet(settings *config.Wallet, client *http.Client, id id.Generator, logger log.Logger) *Wallet {
	return &Wallet{
		config: settings,
		client: client,
		id:     id,
		logger: logger,
	}
}

// 记录令牌用量并返回计费结果；用量全为零时不发送请求。
func (w *Wallet) Token(
	ctx context.Context,
	account, module uint64, model string,
	input, completion, read, creation uint32,
) (result *core.BillingResult, err error) {
	total := input + completion + read + creation
	if total == 0 {
		w.logger.Debug("无需计费", field.New("token", 0))
	}
	if total == 0 {
		return
	}

	fields := gox.Fields[any]{
		field.New("account", account),
		field.New("module", module),
		field.New("model", model),
		field.New("input", input),
		field.New("completion", completion),
		field.New("read", read),
		field.New("creation", creation),
	}
	w.logger.Debug("开始计费", fields[0], fields[1:]...)

	req := new(internal.TokenCallReq)
	req.Account = account
	req.Module = module
	req.Model = model
	req.Inputs = input
	req.Completions = completion
	req.Reads = read
	req.Creations = creation

	if next, sie := w.setId(req); sie != nil {
		err = sie
	} else if rsp, ce := w.recordTokenCall(ctx, req); ce != nil {
		err = fmt.Errorf("请求编号 %d：%w", next, ce)
	} else {
		result = w.setResult(next, rsp, fields)
	}

	return
}

func (w *Wallet) recordTokenCall(
	ctx context.Context, req *internal.TokenCallReq,
) (result *internal.TokenCallRsp, err error) {
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	endpoint := url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(w.config.Hostname, strconv.Itoa(w.config.Port)),
		Path:   path.Join(w.config.Prefix, "token-call-logs"),
	}
	callRsp := new(internal.TokenCallRsp)
	request := w.client.R().SetContext(requestCtx).SetHeader("Content-Type", "application/json").SetBody(req)
	if rsp, requestErr := request.Post(endpoint.String()); requestErr != nil {
		err = requestErr
	} else if !rsp.IsSuccess() {
		err = fmt.Errorf("%w：%s", errWalletHTTPStatus, rsp.Status())
	} else if body := bytes.TrimSpace(rsp.Body()); len(body) == 0 {
		err = errBillingUnconfirmed
	} else if decodeErr := json.Unmarshal(body, callRsp); decodeErr != nil {
		err = fmt.Errorf("%w：%w", errBillingUnconfirmed, decodeErr)
	} else if callRsp.Success == nil {
		err = errBillingUnconfirmed
	} else {
		result = callRsp
	}

	return
}

func (w *Wallet) setResult(id uint64, rsp *internal.TokenCallRsp, fields gox.Fields[any]) (result *core.BillingResult) {
	if !*rsp.Success {
		w.logger.Warn("计费失败", fields[0], fields[1:]...)
	} else {
		w.logger.Debug("计费成功", fields[0], fields[1:]...)
	}

	result = new(core.BillingResult)
	result.Id = id
	result.Success = *rsp.Success
	result.Status = rsp.Status
	return
}

func (w *Wallet) setId(req *internal.TokenCallReq) (id uint64, err error) {
	if value, ne := w.id.Next(); ne != nil {
		err = ne
	} else {
		id = value.Get()
		req.Request = id
	}

	return
}
