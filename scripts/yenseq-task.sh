#!/usr/bin/env bash
# 营序任务开工工具：只处理开发分支与隔离测试；绝不自动安装或部署
set -euo pipefail

die() { printf 'ERROR: %s\n' "$1" >&2; exit 1; }
usage() {
  cat <<'USAGE'
用法:
  bash scripts/yenseq-task.sh show  YS-EX-001  # 打印任务入口
  bash scripts/yenseq-task.sh start YS-EX-001  # 从干净 main 建任务分支
  bash scripts/yenseq-task.sh check YS-EX-001  # 执行该任务的基础回归
  bash scripts/yenseq-task.sh record YS-EX-001 # 创建未完成的验收记录模板
  bash scripts/yenseq-task.sh full  YS-EX-001  # make verify（不等于真库/真机验收）
注意：不能用此脚本发布、安装或触碰客户生产数据。PASS 仅表示运行过的基础检查通过。
USAGE
}

[[ $# -eq 2 ]] || { usage; exit 2; }
action="$1"
task="$2"
[[ "$task" =~ ^YS-EX-0(0[1-9]|[12][0-9]|3[0-9])$ ]] || die "任务 ID 必须是 YS-EX-001 至 YS-EX-039"
root="$(git rev-parse --show-toplevel 2>/dev/null)" || die "请先在 Git 仓库里运行"
cd "$root"
card="docs/brand/tasks/$task.md"
[[ -f "$card" ]] || die "找不到任务卡：$card（先拉取 main）"

run_be() { (cd backend && go test "$@" -count=1); }
run_web() { (cd ui && npm run typecheck && npm test && npm run build); }
run_mp() { (cd miniapp && npm run verify); }

case "$action" in
  show)
    printf '任务卡：%s\n' "$card"
    printf '总执行手册：docs/brand/17-no-questions-execution-handbook.md\n'
    printf '当前 commit：'; git rev-parse --short HEAD
    sed -n '1,65p' "$card"
    ;;
  start)
    [[ -z "$(git status --porcelain)" ]] || die "工作区有未提交改动。请保留修改并用 git worktree 建隔离工作树，不得强制清理。"
    current="$(git branch --show-current)"
    target="task/$task"
    if [[ "$current" == "$target" ]]; then
      printf '已在任务分支：%s\n' "$target"
    elif git show-ref --verify --quiet "refs/heads/$target"; then
      git switch "$target"
    else
      [[ "$current" == "main" ]] || die "当前不是 main。先选择 main 或手动建立独立 worktree，不从其他任务分支叠加。"
      git switch -c "$target"
    fi
    printf '当前 HEAD：'; git rev-parse --short HEAD
    printf '下一步：读取 %s 的第 0 节，从 RED/测试开始。\n' "$card"
    ;;
  check)
    printf '执行 %s 的基础测试（不代替任务卡完整验证）\n' "$task"
    case "$task" in
      YS-EX-001|YS-EX-002|YS-EX-003|YS-EX-004|YS-EX-005)
        run_be ./internal/usecase/auth ./internal/interface/restful/middlewares ;;
      YS-EX-006|YS-EX-016|YS-EX-027|YS-EX-034|YS-EX-039)
        make verify ;;
      YS-EX-007|YS-EX-024)
        run_be ./internal/usecase/inventory ./internal/usecase/stockcount ./internal/usecase/stockadjust
        if [[ "$task" == "YS-EX-024" ]]; then run_web; fi ;;
      YS-EX-008) run_be ./internal/usecase/purchaseinbound ;;
      YS-EX-009) run_be ./internal/usecase/salesoutbound ;;
      YS-EX-010) run_be ./internal/usecase/settlement ./internal/usecase/shared ;;
      YS-EX-011)
        run_be ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound ./internal/usecase/settlement ./internal/usecase/workflow ./internal/usecase/shipment
        run_web ;;
      YS-EX-012) run_be ./internal/usecase/storetransfer ./internal/usecase/workflow ;;
      YS-EX-013) run_be ./internal/usecase/workflow ./internal/usecase/shipment ./internal/usecase/storetransfer ;;
      YS-EX-014) run_be ./internal/interface/restful/middlewares ./internal/usecase/aiquery ;;
      YS-EX-015) run_be ./internal/infrastructure/gateways/persistence/sqlite ./internal/infrastructure/gateways/persistence/postgres ;;
      YS-EX-017) run_be ./internal/usecase/masterdata ;;
      YS-EX-018) run_be ./internal/usecase/masterdata; run_web ;;
      YS-EX-019) run_be ./internal/usecase/stockadjust ./internal/usecase/stockcount ./internal/usecase/settlement ;;
      YS-EX-020) run_web ;;
      YS-EX-021) run_be ./internal/usecase/conversation ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound; run_web ;;
      YS-EX-022) run_be ./internal/usecase/conversation; run_web ;;
      YS-EX-023) run_web; run_mp ;;
      YS-EX-025) run_be ./internal/usecase/dashboard ./internal/usecase/settlement; run_web ;;
      YS-EX-026) run_web; run_mp ;;
      YS-EX-035) run_be ./internal/usecase/storetransfer ./internal/usecase/shipment ./internal/usecase/workflow ;;
      YS-EX-036) run_mp ;;
      *)
        printf '该任务需研究/客户/授权/审批交付，详见任务卡第 0 节；没有真实证据不能自动 PASS。\n'
        ;;
    esac
    printf '基础检查命令结束；请继续任务卡中数据库、E2E、权限和外部验收。不可直接标 DONE。\n'
    ;;
  record)
    dest="docs/brand/task-evidence/$task.md"
    [[ ! -e "$dest" ]] || die "已有验收记录 $dest。不得覆盖。"
    mkdir -p docs/brand/task-evidence
    cat > "$dest" <<'EVIDENCE'
# 任务验收记录（未执行，NOT_RUN）
- 任务 ID：
- 当前 Git commit：
- 负责人 / Reviewer：
- 任务卡链接：
- 业务场景和输入 fixture：
- 改动源码、API / DB 迁移及兼容规则：
- RED 命令、实际失败输出：
- GREEN 命令、实际测试输出：
- 并发/越权/断网/重启/真实数据库验证：
- 部署、备份与回滚证据：
- 产品/用户/渠道实测结果（若适用）：
- 未完成阻断和下一动作：
- 当前结论：NOT_RUN
- 独立验收人/日期：
EVIDENCE
    printf '已建立空白记录：%s\n' "$dest"
    ;;
  full)
    make verify
    printf 'make verify 通过仅说明现有 Go/Web 自动检查完成；真库与用户/平台准入仍必须补做。\n'
    ;;
  *)
    usage; exit 2 ;;
esac
