# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

服务停不下来，请帮我修复。

给服务发 SIGTERM 后，日志里只有 “shutting down server”，始终不打印后台任务停止的日志；后台轮询还在按间隔继续跑事件升级和轨迹补传，进程要靠强杀才能退出。在测试里把后台任务的上下文取消掉，它的启动函数也一直不返回。

期望：上下文一被取消，后台轮询立即结束并返回（并留下停止日志），不再发起新的轮询工作，进程可以正常优雅退出；未取消时按间隔轮询的行为保持不变。修复后请保证 go test -timeout=120s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t011-03
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t011-03.git
- parent SHA：25ee533fb9878c819deaf1a84124a1ac2cc049b2

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t011-03.git bug-repro
cd bug-repro
git checkout --detach 25ee533fb9878c819deaf1a84124a1ac2cc049b2
go test ./internal/worker -run "^TestStartStopsWhenContextCancelled$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run "^TestStartStopsWhenContextCancelled$" -count=1 -v
=== RUN   TestStartStopsWhenContextCancelled
    shutdown_test.go:36: Start did not return within 2s after its context was cancelled
--- FAIL: TestStartStopsWhenContextCancelled (2.04s)
FAIL
FAIL	reserve-patrol/internal/worker	2.085s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run "^TestStartStopsWhenContextCancelled$" -count=1 -v
=== RUN   TestStartStopsWhenContextCancelled
    shutdown_test.go:36: Start did not return within 2s after its context was cancelled
--- FAIL: TestStartStopsWhenContextCancelled (2.03s)
FAIL
FAIL	reserve-patrol/internal/worker	2.035s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/worker -run '^TestStartStopsWhenContextCancelled$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./...、go vet ./... 与 gofmt -l . 干净
取消上下文后 Start 在 2 秒内返回；正常轮询与 RunOnce 行为不变
