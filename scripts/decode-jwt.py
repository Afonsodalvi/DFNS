#!/usr/bin/env python3
"""
Script para decodificar JWT do Dfns e extrair informações importantes.
Uso: python3 scripts/decode-jwt.py "SEU_JWT_TOKEN_AQUI"
"""
import json
import base64
import sys

def decode_jwt(jwt_token):
    """Decodifica um JWT e retorna o payload."""
    if not jwt_token:
        print("❌ Erro: JWT token não fornecido")
        return None
    
    # Remover espaços e quebras de linha
    jwt_token = jwt_token.strip().replace('\n', '').replace(' ', '')
    
    parts = jwt_token.split('.')
    if len(parts) != 3:
        print("❌ Erro: JWT deve ter 3 partes separadas por pontos (Header.Payload.Signature)")
        print(f"   Encontradas {len(parts)} partes")
        return None
    
    # Decode payload (segunda parte)
    payload_b64 = parts[1]
    
    # Adicionar padding se necessário (base64 URL-safe precisa de padding)
    missing_padding = len(payload_b64) % 4
    if missing_padding:
        payload_b64 += '=' * (4 - missing_padding)
    
    try:
        # Decodificar base64 URL-safe
        decoded_bytes = base64.urlsafe_b64decode(payload_b64)
        
        # Converter para string UTF-8
        decoded_str = decoded_bytes.decode('utf-8')
        
        # Tentar corrigir JSON se estiver incompleto (faltando fechamento)
        # Contar chaves abertas e fechadas
        open_braces = decoded_str.count('{')
        close_braces = decoded_str.count('}')
        
        if open_braces > close_braces:
            # Adicionar chaves de fechamento faltantes
            decoded_str += '}' * (open_braces - close_braces)
        
        # Parse JSON
        data = json.loads(decoded_str)
        return data
    except base64.binascii.Error as e:
        print(f"❌ Erro ao decodificar base64: {e}")
        print(f"   Payload (primeiros 50 chars): {parts[1][:50]}...")
        return None
    except UnicodeDecodeError as e:
        print(f"❌ Erro ao decodificar UTF-8: {e}")
        print(f"   Tentando decodificar como bytes...")
        try:
            # Tentar decodificar diretamente como JSON de bytes
            data = json.loads(decoded_bytes)
            return data
        except:
            return None
    except json.JSONDecodeError as e:
        print(f"❌ Erro ao decodificar JSON do payload: {e}")
        print(f"   Payload decodificado (primeiros 200 chars): {decoded_str[:200] if 'decoded_str' in locals() else 'N/A'}...")
        print(f"   Tentando corrigir JSON...")
        # Tentar encontrar onde está o erro
        try:
            # Tentar parse parcial para debug
            print(f"   Erro na linha {e.lineno}, coluna {e.colno}")
        except:
            pass
        return None
    except Exception as e:
        print(f"❌ Erro inesperado ao decodificar JWT: {e}")
        print(f"   Tipo do erro: {type(e).__name__}")
        return None

def extract_info(data):
    """Extrai informações importantes do payload."""
    if not data:
        return
    
    print("\n" + "="*60)
    print("📋 INFORMAÇÕES EXTRAÍDAS DO JWT")
    print("="*60)
    
    # sub (subject) - geralmente é o orgId
    sub = data.get('sub', 'N/A')
    print(f"\n✅ sub (subject / orgId): {sub}")
    
    # app_metadata
    app_metadata = data.get('https://custom/app_metadata', {})
    if app_metadata:
        print(f"\n📦 app_metadata:")
        org_id = app_metadata.get('orgId', 'N/A')
        user_id = app_metadata.get('userId', 'N/A')
        token_kind = app_metadata.get('tokenKind', 'N/A')
        
        print(f"   • orgId: {org_id}")
        print(f"   • userId (Service Account ID): {user_id}")
        print(f"   • tokenKind: {token_kind}")
    
    # Outros campos úteis
    print(f"\n📝 Outros campos:")
    print(f"   • iss (issuer): {data.get('iss', 'N/A')}")
    print(f"   • aud (audience): {data.get('aud', 'N/A')}")
    print(f"   • iat (issued at): {data.get('iat', 'N/A')}")
    print(f"   • exp (expires at): {data.get('exp', 'N/A')}")
    
    print("\n" + "="*60)
    print("💡 VALORES PARA O SECRET:")
    print("="*60)
    print(f"orgId: {sub}")
    if app_metadata.get('userId'):
        print(f"serviceAccountId: {app_metadata.get('userId')}")
    print("="*60 + "\n")

if __name__ == "__main__":
    # Verificar se JWT foi fornecido como argumento
    if len(sys.argv) < 2:
        print("❌ Erro: JWT token não fornecido")
        print("\n📖 Uso:")
        print("   python3 scripts/decode-jwt.py \"SEU_JWT_TOKEN_AQUI\"")
        print("\n💡 Exemplo:")
        print("   python3 scripts/decode-jwt.py \"eyJ0eXAiOiJKV1QiLCJhbGciOiJFZERTQSJ9...\"")
        sys.exit(1)
    
    jwt = sys.argv[1]
    
    print("🔍 Decodificando JWT...")
    data = decode_jwt(jwt)
    
    if data:
        print("\n✅ JWT decodificado com sucesso!")
        print("\n📄 Payload completo:")
        print(json.dumps(data, indent=2))
        
        # Extrair informações importantes
        extract_info(data)
    else:
        print("\n❌ Falha ao decodificar JWT")
        sys.exit(1)

