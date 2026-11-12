# YS-EX-001/002 · 整合入采购候选 · 2026-10-25

状态：`[?]` REVIEW / PARTIAL。安全修复已整合进 `task/YS-EX-008` 源码候选；未提交、推送、重建LPK或部署。整体ERP目标与发布资格尚未完成。

## 候选与修复边界

- 基线：9622e650423cc6d9c58422af6071e69517cf08c0加008原有采购改动。门禁baseline记录55个既有脏文件/未跟踪项，原有采购代码和SQL未改。
- 复用001/002工作树的最小修复、服务测试、SQLite HTTP集成测试及两前缀公开路由断言；没有重写认证模块。
- 删除Register命中旧账号时写口令、改昵称、签发凭据的分支，以及只有该分支使用的helper。请求/成功结构、既有409 EMAIL_EXISTS、DI、序列化和schema不变。
- 服务负例断言拒绝且无副作用；HTTP测试另核对精确409及EMAIL_EXISTS合同。未新增按错误文本比较的Go断言。停用fixture使用项目已有`inactive`枚举。
- 已安装0.5.5仍是旧制品，不能因本地`package.yml`版本相同就认为实机包含补丁；下一制品必须重新构建、赋予可区分版本及摘要并验收。

## 根因与失败证据

Observed：008原候选的隔离负例失败，报告已有账号改变、返回认证结果，HTTP拒绝合同失败。
Expected：匿名注册只能创建新身份；既有账号及身份集合不变，无凭据返回。
Surface：两公开API前缀→Controller.Register→auth.Service.Register→SQLite repository/JWT issuer；测试使用假账号和临时库。

H1（Controller错误映射）已排除：普通本地重复账号正常409；H2（Usecase把外部subject当作账号控制权）confirmed：unit和HTTP同一输入在删除分支前RED、删除后GREEN。

根因位于修复前`auth/main.go:80–93`。对`PasswordHash`写入、`RegisterParams`、所有`.Register(`调用及`hasOIDCBinding`检索后，公开注册同模式入口统一由此修复。已鉴权的成员管理改密有manage_users和owner目标守卫；外部绑定与同步不接收新口令，保持原hash。本轮未改这些通路。

RED命令（仓库根）：

```bash
bash /Users/iluwen/.codex/skills/arc-code/scripts/gate.sh red --task integrate-auth-safety --allow .ai-code-index/daemon.log -- bash -c 'cd backend && go test ./internal/usecase/auth ./internal/interface/restful/controllers -run "TestRegisterRejectsExistingOIDCAccountWithoutVerifiedOwnership|TestRegisterHTTPRejectsExistingAccountsWithoutMutation" -count=1'
```

记录：`.arc/artifacts/integrate-auth-safety/red/red-001.json`，exit 1 / kind assertion。allow只覆盖持续变化的索引日志，没有允许业务源码提前变化。

## 当前验证

| 检查 | 已观察结果与范围 |
| --- | --- |
| 认证、Controller、路由回归 | PASS，`go test ./internal/usecase/auth ./internal/interface/restful/controllers ./internal/interface/restful/router/routes -count=1`，三包退出0；`logs/targeted.txt` |
| 注册race | 初次整合PASS，`go test -race ./internal/usecase/auth ./internal/interface/restful/controllers -run 'TestRegister' -count=3`，退出0；`logs/register-race.txt`。随后将停用fixture对齐inactive，最终验证见下方补充 |
| 严格代码门禁 | 首轮PASS：0 FAIL / 0 NOT_RUN / 0 WARN；覆盖全量Go测试、vet、格式和RED重跑。最终文档及fixture变动后的门禁结果见下方补充 |

上述日志相对`.arc/artifacts/integrate-auth-safety/`；不把无测试包、自动skip或缺外部PG实例的用例算为业务PASS。HTTP集成测试手工注册真实Controller，完整路由组另由注册路由断言核对，不宣称已完成浏览器/真实OIDC E2E。

最终补充：对齐inactive fixture并完成文档同步后，严格门禁再次退出0：0 FAIL / 0 NOT_RUN / 1 WARN，报告`.arc/artifacts/integrate-auth-safety/reports/gate-20261025T072837Z.txt`；全部Go测试、vet、格式、RED原命令重跑及范围检查PASS。WARN只指出HTTP测试在RED后改变，已核对只有两处停用状态从disabled改为项目已有inactive，没有修改拒绝、账号不变性或凭据断言。最终注册race三轮通过（auth 4.905s、controllers 29.062s），日志`logs/register-race-final.txt`。源码摘要记录于`reports/candidate.json`，避免与已安装旧制品混淆。

## 影响面与同步

八项影响查询保存在本轮brief：定义、调用、构造与写入、读取序列化、API客户端、配置装配、测试、文档。Web仅成功时保存凭据且失败展示后端message，无需改接口调用；miniapp未发现注册调用。API合同、安全设计、001/002卡片、总台账及任务索引同步。

## 兼容、回滚与风险

外部账号继续用原OIDC/微信等登录方式；公开注册不能再作为本地设密入口。无schema迁移或数据改写，无需数据回滚；不能无保护回退到含原漏洞的版本。若未来升级出现兼容问题，应保全数据并选择已修复制品，不能重新开放匿名设密。

观察已有`/auth/register`的409/500和原登录方式错误率，不新记邮箱、口令或Token。本轮不撤销历史Token，也不自动重置既有口令；历史影响审计及session撤销分别由006、003/004跟进。

NOT_RUN：新制品构建与升级、真实身份服务商和Web/小程序实测、远程PG及其他账务可靠性、生产观测和独立安全owner验收。并发新邮箱的唯一冲突仍可能是通用500，API文档明确，没有宣称恒定409。
Lark交接：存在.lark.json，但task_base/requirements_base未配置；没有猜测目标、新建资源或发送消息。本地台账作为本轮状态事实保留，待明确现有任务载体后同步。

下一步：003/004会话生命周期与009/010销售、结算守恒继续按既有任务推进；不因本补丁通过就解除公开发布NO-GO。
