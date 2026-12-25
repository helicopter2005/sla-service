from pathlib import Path
import secrets
with Path('.env').open('x',encoding='utf8') as f:
 for l in Path('.env.example').read_text().splitlines():
  print(l+(secrets.token_hex(18) if l.endswith('=') else ''),file=f)
