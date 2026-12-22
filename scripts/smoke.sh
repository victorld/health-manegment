#!/usr/bin/env bash
# 端到端冒烟脚本：启动服务 -> 串行调用全部接口 -> 断言关键返回 -> 清理
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

PORT="${SMOKE_PORT:-18080}"
TMP_DIR="$(mktemp -d)"
BASE="http://127.0.0.1:${PORT}/api/v1"
COOKIE_JAR="${TMP_DIR}/cookies.txt"
SERVER_PID=""

cleanup() {
  if [[ -n "${SERVER_PID}" ]] && kill -0 "${SERVER_PID}" 2>/dev/null; then
    kill "${SERVER_PID}" 2>/dev/null || true
    wait "${SERVER_PID}" 2>/dev/null || true
  fi
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

fail() {
  echo "✗ 冒烟失败：$1" >&2
  if [[ -f "${TMP_DIR}/server.log" ]]; then
    echo "--- 服务日志（末尾 20 行）---" >&2
    tail -20 "${TMP_DIR}/server.log" >&2
  fi
  exit 1
}

assert_eq() {
  if [[ "$1" != "$2" ]]; then
    fail "期望 [$2]，实际 [$1]"
  fi
}

# 从 stdin JSON 中读取点分路径字段，如 data.id
json_get() {
  python3 -c '
import json, sys
path = sys.argv[1].split(".")
data = json.load(sys.stdin)
for key in path:
    data = data[int(key)] if isinstance(data, list) else data[key]
print(data)
' "$1"
}

request() {
  # request METHOD PATH [JSON_BODY] -> 输出响应体
  local method="$1" path="$2" body="${3:-}"
  if [[ -n "${body}" ]]; then
    curl -fsS -b "${COOKIE_JAR}" -X "${method}" "${BASE}${path}" -H "Content-Type: application/json" -d "${body}"
  else
    curl -fsS -b "${COOKIE_JAR}" -X "${method}" "${BASE}${path}"
  fi
}

http_code() {
  # http_code METHOD PATH [JSON_BODY]
  local method="$1" path="$2" body="${3:-}"
  if [[ -n "${body}" ]]; then
    curl -sS -b "${COOKIE_JAR}" -o "${TMP_DIR}/last_body.json" -w '%{http_code}' -X "${method}" "${BASE}${path}" \
      -H "Content-Type: application/json" -d "${body}"
  else
    curl -sS -b "${COOKIE_JAR}" -o "${TMP_DIR}/last_body.json" -w '%{http_code}' -X "${method}" "${BASE}${path}"
  fi
}

echo "==> 构建服务"
go build -o "${TMP_DIR}/health-server" ./cmd/server

echo "==> 启动服务（端口 ${PORT}，临时数据目录 ${TMP_DIR}）"
PORT="${PORT}" DB_PATH="${TMP_DIR}/health.db" UPLOAD_DIR="${TMP_DIR}/uploads" \
  INIT_ACCOUNT_USERNAME="smoke_admin" INIT_ACCOUNT_PASSWORD="smoke_pass_123" \
  "${TMP_DIR}/health-server" > "${TMP_DIR}/server.log" 2>&1 &
SERVER_PID=$!

for _ in $(seq 1 60); do
  if curl -fsS "http://127.0.0.1:${PORT}/healthz" >/dev/null 2>&1; then
    break
  fi
  if ! kill -0 "${SERVER_PID}" 2>/dev/null; then
    fail "服务进程提前退出"
  fi
  sleep 0.3
done
curl -fsS "http://127.0.0.1:${PORT}/healthz" >/dev/null || fail "健康检查 /healthz 未就绪"
echo "✓ 服务已启动"

echo "==> 0. 登录鉴权与防爆破"
# 未登录访问受保护接口返回 401
assert_eq "$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/members")" "401"
assert_eq "$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/auth/me")" "401"
assert_eq "$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/accounts")" "401"
# 错误密码与不存在账号返回统一提示
BAD_PWD_BODY="$(curl -sS -X POST "${BASE}/auth/login" -H "Content-Type: application/json" -d '{"username":"smoke_admin","password":"wrong_password"}')"
NO_USER_BODY="$(curl -sS -X POST "${BASE}/auth/login" -H "Content-Type: application/json" -d '{"username":"no_such_user","password":"wrong_password"}')"
assert_eq "$(echo "${BAD_PWD_BODY}" | json_get message)" "账号或密码错误"
assert_eq "$(echo "${NO_USER_BODY}" | json_get message)" "账号或密码错误"
# 初始账号登录并写入 Cookie
curl -fsS -c "${COOKIE_JAR}" -X POST "${BASE}/auth/login" -H "Content-Type: application/json" \
  -d '{"username":"smoke_admin","password":"smoke_pass_123"}' >/dev/null
assert_eq "$(request GET /auth/me | json_get data.username)" "smoke_admin"
echo "✓ 未登录拦截、统一登录错误提示、初始账号登录均通过"

echo "==> 1. 成员管理"
M1="$(request POST /members '{"name":"张建国","relation":"parent","gender":"male","birth_date":"1962-05-18","phone":"13800000000","height_cm":172,"weight_kg":70,"blood_type":"A","allergies":"青霉素过敏","chronic_diseases":"高血压 10 年","medications":"氨氯地平 5mg 每日一次","lifestyle":"不吸烟，偶尔饮酒"}' | json_get data.id)"
M2="$(request POST /members '{"name":"张小雨","relation":"child","gender":"female","birth_date":"2015-09-01","height_cm":140,"weight_kg":35,"blood_type":"O"}' | json_get data.id)"
[[ "${M1}" != "0" && "${M2}" != "0" ]] || fail "创建成员失败"

M1_BMI="$(request GET "/members/${M1}/summary" | json_get data.bmi)"
assert_eq "${M1_BMI}" "23.7"
MEMBER_COUNT="$(request GET /members | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]))')"
assert_eq "${MEMBER_COUNT}" "2"

assert_eq "$(http_code POST /members '{"relation":"self"}')" "400"
assert_eq "$(http_code POST /members '{"name":"不合规","relation":"self","height_cm":300}')" "400"
assert_eq "$(http_code GET /members/99999)" "404"
UPDATED="$(request PUT "/members/${M1}" '{"weight_kg":80,"allergies":""}')"
assert_eq "$(echo "${UPDATED}" | json_get data.bmi)" "27"
assert_eq "$(echo "${UPDATED}" | json_get data.name)" "张建国"
echo "✓ 成员创建、校验、局部更新、404 均通过"

echo "==> 2. 病历管理"
R1="$(request POST "/members/${M1}/records" '{"record_type":"emergency","visit_type":"emergency","title":"感冒就诊","visit_date":"2026-01-10","hospital":"社区卫生服务中心","department":"全科","doctor":"王医生","medical_record_no":"MZ20260110001","chief_complaint":"咳嗽流涕 3 天","present_illness":"受凉后咳嗽流涕 3 天","past_history":"既往体健","allergy_history":"否认药物过敏史","physical_exam":"咽部充血","auxiliary_exam":"血常规未见异常","diagnosis":"上呼吸道感染","treatment":"对症治疗","advice":"多休息多饮水","treatment_result":"症状好转","total_amount":143.11,"insurance_payment":90.16,"personal_account_payment":52.95,"cash_payment":0,"self_expense":0,"self_pay":52.95}' | json_get data.id)"
R2="$(request POST "/members/${M1}/records" '{"record_type":"checkup","title":"年度体检","visit_date":"2026-03-05","hospital":"市第一人民医院","diagnosis":"未见明显异常"}' | json_get data.id)"
R3="$(request POST "/members/${M1}/records" '{"record_type":"outpatient","title":"高血压复诊","visit_date":"2026-02-01","hospital":"市第一人民医院","department":"心内科","diagnosis":"原发性高血压 2 级"}' | json_get data.id)"
[[ "${R1}" != "0" && "${R2}" != "0" && "${R3}" != "0" ]] || fail "创建病历失败"

R1_DETAIL="$(request GET "/records/${R1}")"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.record_type_text)" "急诊病历"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.visit_type_text)" "急诊"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.medical_record_no)" "MZ20260110001"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.present_illness)" "受凉后咳嗽流涕 3 天"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.treatment_result)" "症状好转"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.total_amount)" "143.11"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.insurance_payment)" "90.16"
assert_eq "$(echo "${R1_DETAIL}" | json_get data.self_pay)" "52.95"
R2_DETAIL="$(request GET "/records/${R2}")"
assert_eq "$(echo "${R2_DETAIL}" | json_get data.visit_type_text)" "门诊"

assert_eq "$(request GET "/members/${M1}/records" | json_get data.total)" "3"
LIST="$(request GET "/members/${M1}/records")"
FIRST_TITLE="$(echo "${LIST}" | json_get data.list.0.title)"
assert_eq "${FIRST_TITLE}" "年度体检"
assert_eq "$(request GET "/members/${M1}/records?record_type=outpatient" | json_get data.total)" "1"
assert_eq "$(request GET "/members/${M1}/records?record_type=emergency" | json_get data.total)" "1"
assert_eq "$(request GET "/members/${M1}/records?keyword=%E9%AB%98%E8%A1%80%E5%8E%8B" | json_get data.total)" "1"
assert_eq "$(request GET "/members/${M1}/records?start_date=2026-02-01&end_date=2026-02-28" | json_get data.total)" "1"
assert_eq "$(request GET "/members/${M1}/records?page=1&page_size=2" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]["list"]))')" "2"
assert_eq "$(request GET "/members/${M1}/timeline" | json_get data.total)" "3"
assert_eq "$(request GET "/members/${M2}/records" | json_get data.total)" "0"

assert_eq "$(http_code POST "/members/${M1}/records" '{"record_type":"bad","title":"非法类型","visit_date":"2026-01-01"}')" "400"
assert_eq "$(http_code POST "/members/${M1}/records" '{"record_type":"outpatient","title":"未来","visit_date":"2099-01-01"}')" "400"
assert_eq "$(http_code POST "/members/${M1}/records" '{"record_type":"outpatient","visit_type":"bad","title":"非法就诊类型","visit_date":"2026-01-01"}')" "400"
assert_eq "$(http_code POST "/members/${M1}/records" '{"record_type":"outpatient","title":"负费用","visit_date":"2026-01-01","total_amount":-1}')" "400"
assert_eq "$(http_code POST /members/99999/records '{"record_type":"outpatient","title":"不存在成员","visit_date":"2026-01-01"}')" "404"
assert_eq "$(http_code GET /records/99999)" "404"

SUMMARY="$(request GET "/members/${M1}/summary")"
assert_eq "$(echo "${SUMMARY}" | json_get data.record_count)" "3"
assert_eq "$(echo "${SUMMARY}" | json_get data.latest_record.title)" "年度体检"
assert_eq "$(echo "${SUMMARY}" | json_get data.latest_record.visit_date)" "2026-03-05"
echo "✓ 病历增删改查、筛选、分页、时间线、概览均通过"

echo "==> 3. 附件上传与下载"
python3 -c 'open("'"${TMP_DIR}/report.png"'","wb").write(bytes([0x89,80,78,71,13,10,26,10]) + b"fake-png-content")'
printf 'not allowed' > "${TMP_DIR}/note.txt"

UPLOAD_RESP="$(curl -fsS -b "${COOKIE_JAR}" -X POST "${BASE}/records/${R1}/attachments" -F "category=invoice" -F "files=@${TMP_DIR}/report.png;filename=检查报告.png")"
ATT_ID="$(echo "${UPLOAD_RESP}" | json_get data.0.id)"
assert_eq "$(echo "${UPLOAD_RESP}" | json_get data.0.file_type)" "image/png"
assert_eq "$(echo "${UPLOAD_RESP}" | json_get data.0.category)" "invoice"
assert_eq "$(echo "${UPLOAD_RESP}" | json_get data.0.category_text)" "发票"
ATT_COUNT="$(request GET "/records/${R1}" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]["attachments"]))')"
assert_eq "${ATT_COUNT}" "1"

DEFAULT_CAT_RESP="$(curl -fsS -b "${COOKIE_JAR}" -X POST "${BASE}/records/${R1}/attachments" -F "files=@${TMP_DIR}/report.png;filename=未分类.png")"
assert_eq "$(echo "${DEFAULT_CAT_RESP}" | json_get data.0.category)" "other"
assert_eq "$(echo "${DEFAULT_CAT_RESP}" | json_get data.0.category_text)" "其他"
DEFAULT_CAT_ID="$(echo "${DEFAULT_CAT_RESP}" | json_get data.0.id)"
curl -fsS -b "${COOKIE_JAR}" -X DELETE "${BASE}/attachments/${DEFAULT_CAT_ID}" >/dev/null

curl -fsS -b "${COOKIE_JAR}" -o "${TMP_DIR}/downloaded.png" "${BASE}/attachments/${ATT_ID}/download"
cmp -s "${TMP_DIR}/report.png" "${TMP_DIR}/downloaded.png" || fail "下载文件内容与原文件不一致"

# 附件预览：未登录 401；登录后 inline 返回且内容一致
assert_eq "$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/attachments/${ATT_ID}/preview")" "401"
PREVIEW_HEADERS="$(curl -fsS -b "${COOKIE_JAR}" -D - -o "${TMP_DIR}/previewed.png" "${BASE}/attachments/${ATT_ID}/preview")"
cmp -s "${TMP_DIR}/report.png" "${TMP_DIR}/previewed.png" || fail "预览文件内容与原文件不一致"
echo "${PREVIEW_HEADERS}" | grep -qi '^content-disposition: inline' || fail "预览响应头不是 inline"
echo "${PREVIEW_HEADERS}" | grep -qi '^content-type: image/png' || fail "预览 Content-Type 不正确"

assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' -X POST "${BASE}/records/${R1}/attachments" -F "category=bad_cat" -F "files=@${TMP_DIR}/report.png")" "400"
assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' -X POST "${BASE}/records/${R1}/attachments" -F "files=@${TMP_DIR}/note.txt")" "400"
printf 'fake png' > "${TMP_DIR}/fake.png"
assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' -X POST "${BASE}/records/${R1}/attachments" -F "files=@${TMP_DIR}/fake.png")" "400"
echo "✓ 附件上传、分类、MIME 校验、下载、预览均通过"

echo "==> 4. 更新与删除病历"
UPDATED_R="$(request PUT "/records/${R1}" '{"title":"感冒复诊","diagnosis":"急性上呼吸道感染","visit_type":"inpatient","treatment_result":"痊愈"}')"
assert_eq "$(echo "${UPDATED_R}" | json_get data.title)" "感冒复诊"
assert_eq "$(echo "${UPDATED_R}" | json_get data.visit_date)" "2026-01-10"
assert_eq "$(echo "${UPDATED_R}" | json_get data.visit_type_text)" "住院"
assert_eq "$(echo "${UPDATED_R}" | json_get data.treatment_result)" "痊愈"
request DELETE "/records/${R1}" >/dev/null
assert_eq "$(http_code GET "/records/${R1}")" "404"
assert_eq "$(http_code GET "/attachments/${ATT_ID}/download")" "404"
[[ -z "$(ls -A "${TMP_DIR}/uploads")" ]] || fail "删除病历后磁盘附件未清理"
assert_eq "$(request GET "/members/${M1}/records" | json_get data.total)" "2"
echo "✓ 病历更新、删除及附件清理均通过"

echo "==> 5. 删除成员级联"
request DELETE "/members/${M1}" >/dev/null
assert_eq "$(http_code GET "/members/${M1}")" "404"
assert_eq "$(http_code GET "/members/${M1}/summary")" "404"
assert_eq "$(http_code GET "/members/${M1}/records")" "404"
assert_eq "$(http_code GET "/records/${R2}")" "404"
echo "✓ 成员软删除及级联均通过"

echo "==> 6. 账号管理与登出"
ACC_ID="$(request POST /accounts '{"username":"smoke_user","password":"smoke123"}' | json_get data.id)"
[[ "${ACC_ID}" != "0" ]] || fail "创建账号失败"
assert_eq "$(http_code POST /accounts '{"username":"smoke_user","password":"smoke123"}')" "409"
assert_eq "$(request PUT "/accounts/${ACC_ID}" '{"password":"smoke456"}' | json_get data.username)" "smoke_user"
assert_eq "$(http_code POST /auth/login '{"username":"smoke_user","password":"smoke123"}')" "401"
assert_eq "$(http_code POST /auth/login '{"username":"smoke_user","password":"smoke456"}')" "200"
assert_eq "$(http_code PUT "/accounts/${ACC_ID}" '{"status":"disabled"}')" "200"
assert_eq "$(http_code POST /auth/login '{"username":"smoke_user","password":"smoke456"}')" "401"
assert_eq "$(http_code DELETE "/accounts/${ACC_ID}")" "200"
assert_eq "$(http_code DELETE "/accounts/${ACC_ID}")" "404"
# 登出后会话失效
curl -fsS -b "${COOKIE_JAR}" -c "${COOKIE_JAR}" -X POST "${BASE}/auth/logout" >/dev/null
assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' "${BASE}/members")" "401"
echo "✓ 账号创建、重名 409、改密、禁用、删除及登出均通过"

echo "==> 7. 体检记录（指标、异常筛选、历史对比、PDF 附件）"
# 重新登录初始账号
curl -fsS -c "${COOKIE_JAR}" -X POST "${BASE}/auth/login" -H "Content-Type: application/json" \
  -d '{"username":"smoke_admin","password":"smoke_pass_123"}' >/dev/null
CM="${M2}"
CE1="$(request POST "/members/${CM}/checkups" '{"exam_date":"2025-03-08","title":"2025年健康体检","institution":"示例体检中心","report_no":"R2025","summary":"低密度脂蛋白升高；甲状腺结节","results":[{"indicator_code":"ldl_c","name":"低密度脂蛋白胆固醇（LDL-C）","category":"biochemistry","value":"3.73","unit":"mmol/L","reference_range":"0—3.37"},{"indicator_code":"hdl_c","name":"高密度脂蛋白胆固醇（HDL-C）","category":"biochemistry","value":"1.14","unit":"mmol/L","reference_range":"1.04—1.55"},{"indicator_code":"us_thyroid","name":"甲状腺彩超","category":"imaging","value":"双侧甲状腺腺体回声欠均匀，右侧囊性结节","reference_range":"未见明显异常"}]}' | json_get data.id)"
CE2="$(request POST "/members/${CM}/checkups" '{"exam_date":"2026-06-02","title":"2026年健康体检","institution":"示例体检中心","results":[{"indicator_code":"ldl_c","name":"低密度脂蛋白胆固醇（LDL-C）","category":"biochemistry","value":"3.48","unit":"mmol/L","reference_range":"0—3.37"},{"indicator_code":"alt","name":"丙氨酸氨基转移酶（ALT）","category":"biochemistry","value":"53","unit":"U/L","reference_range":"9—50"}]}' | json_get data.id)"
[[ "${CE1}" != "0" && "${CE2}" != "0" ]] || fail "创建体检记录失败"
assert_eq "$(request GET "/checkups/${CE1}" | json_get data.total_count)" "3"
assert_eq "$(request GET "/checkups/${CE1}" | json_get data.abnormal_count)" "2"
assert_eq "$(request GET "/members/${CM}/checkups" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]))')" "2"
assert_eq "$(request GET "/members/${CM}/checkups" | json_get data.0.exam_date)" "2026-06-02"

# 异常筛选
assert_eq "$(request GET "/checkups/${CE1}?abnormal=1" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]["results"]))')" "2"
assert_eq "$(request GET "/checkups/${CE1}?abnormal=1&category=biochemistry" | json_get data.results.0.abnormal_flag)" "high"
assert_eq "$(request GET "/checkups/${CE1}?keyword=%E7%94%B2%E7%8A%B6%E8%85%BA" | json_get data.results.0.abnormal_flag)" "abnormal"
assert_eq "$(request GET "/checkups/${CE1}?abnormal=1&category=imaging" | python3 -c 'import json,sys; r=json.load(sys.stdin)["data"]["results"]; print(len(r), bool(r[0]["description"]))')" "1 True"
assert_eq "$(http_code GET "/checkups/${CE1}?category=bad")" "400"

# 新增/更新/删除结果
RES_UA="$(request POST "/checkups/${CE2}/results" '{"indicator_code":"ua","name":"尿酸（UA）","category":"biochemistry","value":"445","unit":"μmol/L","reference_range":"208—428"}')"
RES_UA_ID="$(echo "${RES_UA}" | json_get data.id)"
assert_eq "$(echo "${RES_UA}" | json_get data.abnormal_flag)" "high"
assert_eq "$(request PUT "/checkup-results/${RES_UA_ID}" '{"value":"400"}' | json_get data.abnormal_flag)" "normal"
assert_eq "$(request PUT "/checkup-results/${RES_UA_ID}" '{"value":"445","abnormal_flag":"high","abnormality":"增高"}' | json_get data.abnormal_flag)" "high"

# 成员指标汇总与历史对比
LDL_IND_ID="$(request GET "/members/${CM}/checkup-indicators" | python3 -c 'import json,sys; d=json.load(sys.stdin)["data"]; print(next(x["id"] for x in d if x["code"]=="ldl_c"))')"
assert_eq "$(request GET "/members/${CM}/checkup-indicators" | python3 -c 'import json,sys; d=json.load(sys.stdin)["data"]; x=next(i for i in d if i["code"]=="ldl_c"); print(x["result_count"], x["abnormal_count"], x["latest_value"], bool(x["description"]))')" "2 2 3.48 True"
TREND="$(request GET "/members/${CM}/checkup-indicators/${LDL_IND_ID}/history")"
assert_eq "$(echo "${TREND}" | python3 -c 'import json,sys; p=json.load(sys.stdin)["data"]["points"]; print(len(p), p[0]["exam_date"], p[1]["exam_date"])')" "2 2025-03-08 2026-06-02"
assert_eq "$(echo "${TREND}" | json_get data.points.1.change)" "down"
assert_eq "$(echo "${TREND}" | json_get data.points.1.delta)" "-0.25"

# 跨体检异常汇总
ABN="$(request GET "/members/${CM}/checkup-results?abnormal=1&page_size=100")"
assert_eq "$(echo "${ABN}" | json_get data.total)" "5"
assert_eq "$(echo "${ABN}" | python3 -c 'import json,sys; r=json.load(sys.stdin)["data"]["list"][0]; print(bool(r["exam_date"]), bool(r["exam_title"]), bool(r["description"]))')" "True True True"
assert_eq "$(request GET "/members/${CM}/checkup-results?abnormal=1&indicator_id=${LDL_IND_ID}" | json_get data.total)" "2"

# PDF 附件上传、预览、下载、删除
printf '%%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%%%EOF\n' > "${TMP_DIR}/checkup.pdf"
printf 'not allowed' > "${TMP_DIR}/checkup.txt"
printf 'fake pdf' > "${TMP_DIR}/fake-checkup.pdf"
CE_ATT_RESP="$(curl -fsS -b "${COOKIE_JAR}" -X POST "${BASE}/checkups/${CE1}/attachments" -F "files=@${TMP_DIR}/checkup.pdf;filename=2025体检报告.pdf")"
CE_ATT_ID="$(echo "${CE_ATT_RESP}" | json_get data.0.id)"
assert_eq "$(echo "${CE_ATT_RESP}" | json_get data.0.file_type)" "application/pdf"
assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' -X POST "${BASE}/checkups/${CE1}/attachments" -F "files=@${TMP_DIR}/checkup.txt")" "400"
assert_eq "$(curl -sS -b "${COOKIE_JAR}" -o /dev/null -w '%{http_code}' -X POST "${BASE}/checkups/${CE1}/attachments" -F "files=@${TMP_DIR}/fake-checkup.pdf")" "400"
assert_eq "$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/checkup-attachments/${CE_ATT_ID}/preview")" "401"
CE_PREV_HEADERS="$(curl -fsS -b "${COOKIE_JAR}" -D - -o "${TMP_DIR}/checkup-previewed.pdf" "${BASE}/checkup-attachments/${CE_ATT_ID}/preview")"
cmp -s "${TMP_DIR}/checkup.pdf" "${TMP_DIR}/checkup-previewed.pdf" || fail "体检附件预览内容不一致"
echo "${CE_PREV_HEADERS}" | grep -qi '^content-disposition: inline' || fail "体检附件预览不是 inline"
echo "${CE_PREV_HEADERS}" | grep -qi '^content-type: application/pdf' || fail "体检附件预览 Content-Type 不正确"
curl -fsS -b "${COOKIE_JAR}" -o "${TMP_DIR}/checkup-downloaded.pdf" "${BASE}/checkup-attachments/${CE_ATT_ID}/download"
cmp -s "${TMP_DIR}/checkup.pdf" "${TMP_DIR}/checkup-downloaded.pdf" || fail "体检附件下载内容不一致"
request DELETE "/checkup-attachments/${CE_ATT_ID}" >/dev/null
assert_eq "$(http_code GET "/checkup-attachments/${CE_ATT_ID}/preview")" "404"
[[ -z "$(ls -A "${TMP_DIR}/uploads")" ]] || fail "删除体检附件后磁盘文件未清理"

# 删除体检级联清理
request DELETE "/checkups/${CE1}" >/dev/null
assert_eq "$(http_code GET "/checkups/${CE1}")" "404"
assert_eq "$(request GET "/members/${CM}/checkups" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["data"]))')" "1"
assert_eq "$(request GET "/members/${CM}/checkup-indicators/${LDL_IND_ID}/history" | json_get data.points.0.value)" "3.48"
echo "✓ 体检记录、指标自动判定、异常筛选、历史对比、PDF 附件及级联清理均通过"

echo ""
echo "🎉 全部冒烟检查通过"
