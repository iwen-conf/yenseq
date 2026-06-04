# ONC-Arch 委托记录（2026-06-02 已全部派给 Codex）

18 个真实任务已通过 `aitask task create --target codex` 委托，brief 经 `--inputs` 指向
`tasks/delegations/onc-arch-T*.md`。状态均为 `delegated`，assignee=`codex`。

| 步 | task_id | brief |
|----|---------|-------|
| T1  | task_01KT3XC90S8H0PM32XFWP877EV | onc-arch-T1.md |
| T2  | task_01KT3XDT9P0GK5R7B8X42DZE7Y | onc-arch-T2.md |
| T3  | task_01KT3XDTB8CE5F3N9RWYGXEDC3 | onc-arch-T3.md |
| T4  | task_01KT3XDTCEFF76NFXEC0EG2DGX | onc-arch-T4.md |
| T5  | task_01KT3XDTDNTE1FK8QE8E8FV9KD | onc-arch-T5.md |
| T6  | task_01KT3XDTESSKCBKHWFQRSCTPCK | onc-arch-T6.md |
| T7  | task_01KT3XDTFW2PWVK1Y6JJFTWF37 | onc-arch-T7.md |
| T8a | task_01KT3XG1P95QD0Y479WZR3DT4W | onc-arch-T8a.md |
| T8b | task_01KT3XG1QVAN3R8KCV8N7QXM8F | onc-arch-T8b.md |
| T8c | task_01KT3XG1S241JJS8VH7C005AX9 | onc-arch-T8c.md |
| T9  | task_01KT3XG1T4D57GB7QR6GWZ5S97 | onc-arch-T9.md |
| T10 | task_01KT3XG1V4QTDDHCXS5ST1MGTR | onc-arch-T10.md |
| T11 | task_01KT3XG1W8F6Q9P8TD450G1BM0 | onc-arch-T11.md |
| T12 | task_01KT3XG1XEDW8BMNBNA375Q28N | onc-arch-T12.md |
| T13 | task_01KT3XG1YGFE34Z9NX2363312G | onc-arch-T13.md |
| T14 | task_01KT3XH40P6HEQ818PRYVY9W7J | onc-arch-T14.md |
| T15 | task_01KT3XH42B4KWW1EE6YTSKCJS7 | onc-arch-T15.md |
| T16 | task_01KT3XH43MD34AYKDTHX160NEZ | onc-arch-T16.md |

## 未解决：3 个探测垃圾任务清不掉
- task_01KT3H7FQB1HC9939CQQV01KW7 (ONC-Arch T1 probe) — status `submitted`，
  review --approve/--reject 均报 TASK_STATUS_INVALID（需操作其衍生 review-task，
  当前 coordinator 不可达 + daemon 离线）。空壳无产出。
- task_01KT3H8TZZMNM51EJK809ZDQVV (probeA) — `blocked`，fail 要求 active run，无法终结。
- task_01KT3H8V2KNR170SQVTJMETRPK (probeC) — `blocked`，同上。
这三个无 brief/无真实产出，是列表噪声，不会被 Codex 执行成代码。
