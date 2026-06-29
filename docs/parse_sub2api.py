#!/usr/bin/env python3
import json
import os

input_file = os.path.join(os.path.dirname(__file__), "team-100-sub2api.json")
output_dir = os.path.join(os.path.dirname(__file__), "sub2api_accounts")

os.makedirs(output_dir, exist_ok=True)

with open(input_file, "r", encoding="utf-8") as f:
    data = json.load(f)

accounts = data.get("accounts", [])
success = 0

for i, account in enumerate(accounts):
    credentials = account.get("credentials", {})
    if not credentials:
        print(f"[跳过] 第 {i+1} 条记录没有 credentials")
        continue

    out_path = os.path.join(output_dir, f"account_{i+1:03d}.json")
    with open(out_path, "w", encoding="utf-8") as f_out:
        json.dump(credentials, f_out, ensure_ascii=False, indent=2)

    success += 1

print(f"\n完成：共处理 {len(accounts)} 条，成功生成 {success} 个 JSON 文件")
print(f"输出目录：{output_dir}")
