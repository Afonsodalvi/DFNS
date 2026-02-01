#!/usr/bin/env python3
"""
Script para extrair e formatar chaves RSA do output do terminal
"""

# Chaves extraídas do terminal selection
private_key = """-----BEGIN PRIVATE KEY-----
...........................
-----END PRIVATE KEY-----"""

public_key = """-----BEGIN PUBLIC KEY-----
...........................
-----END PUBLIC KEY-----"""

# Formatar para JSON (substituir \n por \\n)
private_key_json = private_key.replace('\n', '\\n')
public_key_json = public_key.replace('\n', '\\n')

print("Private Key (JSON format):")
print(private_key_json)
print("\n" + "="*80 + "\n")
print("Public Key (JSON format):")
print(public_key_json)

# Salvar em arquivos
with open('dfns-private-key-json.txt', 'w') as f:
    f.write(private_key_json)

with open('dfns-public-key-json.txt', 'w') as f:
    f.write(public_key_json)

print("\n✅ Chaves salvas em:")
print("   - dfns-private-key-json.txt")
print("   - dfns-public-key-json.txt")

