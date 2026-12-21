# errgroup
[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/errgroup.svg)](https://pkg.go.dev/github.com/min0625/errgroup)
[![codecov](https://codecov.io/gh/min0625/errgroup/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/errgroup)

[English](README.md) | **繁體中文**

可直接替換 `golang.org/x/sync/errgroup` 的套件,會回收 goroutine 中的 panic,並在 `Wait` 呼叫中重新拋出。除了 goroutine panic 時的行為外,其餘與原版相同,詳見[Panic 行為](#panic-行為)。

參考:https://github.com/golang/go/issues/53757

## 套件

| 套件 | 說明 |
|---|---|
| `github.com/min0625/errgroup` | `golang.org/x/sync/errgroup` 的直接替換版,額外提供 panic 回收 |
| [`github.com/min0625/errgroup/x/errgroup`](x/errgroup/README.zh-TW.md) | 情境感知(context-aware)變體 — 直接將 `context.Context` 傳入每個 goroutine 函式 |

## 安裝
```sh
go get github.com/min0625/errgroup
```

## 範例
```go
package main

import (
	"fmt"

	"github.com/min0625/errgroup"
)

func main() {
	// 此範例使用 "github.com/min0625/errgroup",它會捕捉 panic。
	// 若改為匯入 "golang.org/x/sync/errgroup",則不會捕捉 panic。
	// 你可以在 Go Playground 試玩:https://go.dev/play/p/7pUX6uQ2mCH
	var g errgroup.Group

	defer func() {
		// 會捕捉到 panic。
		if p := recover(); p != nil {
			switch t := p.(type) {
			case errgroup.PanicValue:
				fmt.Println(t.Recovered)
			case errgroup.PanicError:
				fmt.Println(t.Recovered)
			}
		}
	}()

	g.Go(func() error {
		// 做些事情
		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	if err := g.Wait(); err != nil {
		// 處理錯誤
		fmt.Println(err)
		return
	}

	// Output: oops
}
```

## Panic 行為

由 `Go` 或 `TryGo` 啟動的 goroutine 若發生 panic,會被捕捉並在 `Wait` 中重新拋出,並包裝為:

- `PanicError` — 當 panic 的值實作了 `error` 介面時
- `PanicValue` — 其他所有情況

兩種型別都會提供 `Stack` 欄位,內含 panic 發生當下所擷取的堆疊追蹤(stack trace)。它們的文字(`PanicError.Error()`、`PanicValue.String()`)都包含這段 stack,因此會有多行,且含內部檔案路徑與函式名稱:請勿直接回傳給外部。需要單行訊息時,請使用 `Recovered`。

若有多個 goroutine 同時 panic,只有第一個 panic 會被傳播,其餘會被靜默丟棄。

`Wait` 會等群組內所有 goroutine 都結束後才重新拋出 panic,因此 recover 之後不會留下仍在執行的 goroutine。使用 `WithContext` 時,任一 goroutine panic 就會立即取消 context;goroutine 應監看 `ctx.Done()`,否則 `Wait` 與 panic 會延後到它們結束為止。若有 goroutine 在等待已 panic 的 goroutine(例如 channel、鎖或 `sync.WaitGroup`),且未監看 `ctx.Done()`(零值 `Group` 沒有 context),`Wait` 會永遠卡住,panic 也不會出現。

panic 只會由 `Wait` 回報:若從未呼叫或無法執行到 `Wait`,panic 就會遺失。這是與 `golang.org/x/sync/errgroup` 最主要的差異,後者的 panic 會讓程式立即當掉。`runtime.Goexit` 不會被傳播。

### 與 Go 官方提案的關係

[golang/go#53757](https://github.com/golang/go/issues/53757) 提出了這個行為,`golang.org/x/sync` v0.14.0 曾實作,但 v0.16.0 已撤回,Go 團隊也確認不再打算實作。撤回時引用了 [#74275](https://github.com/golang/go/issues/74275)、[#74304](https://github.com/golang/go/issues/74304)、[#74306](https://github.com/golang/go/issues/74306),理由是:

- panic 會延後到 `Wait` 才拋出,可能距離發生時已經很久;
- panic 的 goroutine 的 stack 變成一般的值,讀取 goroutine stack 的監控工具看不到;
- 可能造成死結而完全看不到 panic:panic 可能讓程式陷入無法執行到 `Wait` 的狀態。

這些取捨同樣適用於本套件。`PanicError` 與 `PanicValue` 的文字都包含 stack,因此 crash log 看得到 panic 發生的位置。若希望 panic 立即讓程式當掉,請使用 `golang.org/x/sync/errgroup`,並視需要在函式內自行 `recover`。
