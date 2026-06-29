#!/usr/bin/env python3
import json
import os

input_file = os.path.join(os.path.dirname(__file__), "100个新的codex 200刀加加好友.txt")
output_dir = os.path.join(os.path.dirname(__file__), "codex_accounts")

os.makedirs(output_dir, exist_ok=True)

with open(input_file, "r", encoding="utf-8") as f:
    lines = [line.strip() for line in f if line.strip()]

success = 0
for i, line in enumerate(lines):
    parts = line.split("\t")
    if len(parts) != 4:
        print(f"[跳过] 第 {i+1} 行字段数不对（期望4，实际{len(parts)}）")
        continue

    access_token, email, jwt_token, rt_client = parts

    # refresh_token 和 client_id 用 | 分隔
    if "|" not in rt_client:
        print(f"[跳过] 第 {i+1} 行 refresh_token|client_id 格式不对")
        continue

    # 从右边分割，只分一次，防止 refresh_token 本身含 |
    rt_parts = rt_client.rsplit("|", 1)
    refresh_token = rt_parts[0]
    client_id = rt_parts[1]

    data = {
        "access_token": access_token,
        "email": email,
        "jwt_token": jwt_token,
        "refresh_token": refresh_token,
        "client_id": client_id,
        "type": "codex",
        "plan_type": "team",
    }

    out_path = os.path.join(output_dir, f"account_{i+1:03d}.json")
    with open(out_path, "w", encoding="utf-8") as f_out:
        json.dump(data, f_out, ensure_ascii=False, indent=2)

    success += 1

print(f"\n完成：共处理 {len(lines)} 行，成功生成 {success} 个 JSON 文件")
print(f"输出目录：{output_dir}")
