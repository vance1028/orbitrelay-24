# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

同一身份的地面站操作员重复登记后，接口给出 500/internal_error，没有按协议返回 409/conflict，控制台遂将输入冲突显示成系统故障。请先不要修改目标仓库代码，保存复现得到的 HTTP 结果，并沿 error chain 找出业务错误身份消失的边界，以源码证据支撑判断。诊断完成前，生产实现、测试和配置保持原状。

## 含 Bug 版本

- 仓库：vance1028/orbitrelay-24
- 仓库地址：https://github.com/vance1028/orbitrelay-24.git
- parent SHA：934e79d1ce936ca2b61b1cee2942b6e8ef66a706

## 复现步骤

```bash
git clone -- https://github.com/vance1028/orbitrelay-24.git bug-repro
cd bug-repro
git checkout --detach 934e79d1ce936ca2b61b1cee2942b6e8ef66a706
go test ./internal/httpapi -run ^TestGroundStationOperatorConflictKeepsItsHTTPClassification$ -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi -run ^TestGroundStationOperatorConflictKeepsItsHTTPClassification$ -count=1 -v
=== RUN   TestGroundStationOperatorConflictKeepsItsHTTPClassification
    conservator_conflict_contract_test.go:35: status=500 body={"code":"internal_error","message":"register ground_station_operator: conflict","request_id":"56d7700a-bd82-4614-a398-ed80619bcbd0"}
--- FAIL: TestGroundStationOperatorConflictKeepsItsHTTPClassification (0.00s)
FAIL
FAIL	satlink-command-center/internal/httpapi	0.003s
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
$ go test ./internal/httpapi -run ^TestGroundStationOperatorConflictKeepsItsHTTPClassification$ -count=1 -v
=== RUN   TestGroundStationOperatorConflictKeepsItsHTTPClassification
    conservator_conflict_contract_test.go:35: status=500 body={"code":"internal_error","message":"register ground_station_operator: conflict","request_id":"dbe93798-21a3-4aa2-aa33-bd2f8e043519"}
--- FAIL: TestGroundStationOperatorConflictKeepsItsHTTPClassification (0.05s)
FAIL
FAIL	satlink-command-center/internal/httpapi	0.357s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

只有在保存复现得到的 HTTP 结果，并沿 error chain 找出业务错误身份消失的边界，以源码证据支撑判断得到可复核解释后，诊断才算完成。结论应指出发生错误行为的 Go 文件和符号，以错误链、接口响应和对应源码路径证明因果关系，而不是复述 TestGroundStationOperatorConflictKeepsItsHTTPClassification 的表面报错；目标仓库代码、测试和配置零改动。
