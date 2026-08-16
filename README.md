# breaker

连续失败熔断器。关闭、打开、半开三态：失败达阈值打开，冷却后半开放行，成功则关闭。

```go
b, _ := breaker.New(2, time.Second)
b.Record(false)
fmt.Println(b.State(), b.Allow())
```

演示命令：

```bash
go run ./cmd/breaker
```
