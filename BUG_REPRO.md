# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

请修复以下问题：分配窗口已经结束但状态仍是 planned 时，后台激活任务仍会把它改成 active。

期望行为：后台只能激活 starts_at 已到且 ends_at 尚未到的 planned 分配，过期分配保持原状态。

修复后请确保相关既有功能不受影响。

## 含 Bug 版本

- 仓库：vance1028/graniteflux3-17
- 仓库地址：https://github.com/vance1028/graniteflux3-17.git
- parent SHA：fd74c1416e63831196e5bc178a4641d1f477dc41

## 复现步骤

```bash
git clone -- https://github.com/vance1028/graniteflux3-17.git bug-repro
cd bug-repro
git checkout --detach fd74c1416e63831196e5bc178a4641d1f477dc41
go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsPlanned$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsPlanned$" -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsPlanned
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsPlanned (0.28s)
FAIL
FAIL	environment-sample-platform/internal/integration	0.280s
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
$ go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsPlanned$" -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsPlanned
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsPlanned (0.40s)
FAIL
FAIL	environment-sample-platform/internal/integration	0.532s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，后台只能激活 starts_at 已到且 ends_at 尚未到的 planned 分配，过期分配保持原状态。
定向验证 go test ./internal/integration -run '^TestAssignmentWorkerLeavesEndedAssignmentsPlanned$' -count=1 -v 必须通过，相关包测试和 go test ./... -count=1 必须通过，go vet ./... 与 go build ./... 必须通过。
不得删除或跳过公开测试、降低断言强度或绕过目标业务逻辑。
