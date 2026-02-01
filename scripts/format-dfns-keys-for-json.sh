#!/bin/bash

# Script para formatar chaves PEM do Dfns para formato JSON-safe
# Uso: ./format-dfns-keys-for-json.sh <caminho-para-private-key.pem> <caminho-para-public-key.pem>

if [ $# -ne 2 ]; then
    echo "Uso: $0 <private-key.pem> <public-key.pem>"
    echo "Exemplo: $0 ~/dfns-keys/dfns-private-key.pem ~/dfns-keys/dfns-public-key.pem"
    exit 1
fi

PRIVATE_KEY_FILE=$1
PUBLIC_KEY_FILE=$2

if [ ! -f "$PRIVATE_KEY_FILE" ]; then
    echo "❌ Erro: Arquivo de chave privada não encontrado: $PRIVATE_KEY_FILE"
    exit 1
fi

if [ ! -f "$PUBLIC_KEY_FILE" ]; then
    echo "❌ Erro: Arquivo de chave pública não encontrado: $PUBLIC_KEY_FILE"
    exit 1
fi

echo "📝 Formatando chaves PEM para formato JSON-safe..."
echo ""

# Converter quebras de linha para \n e escapar aspas
PRIVATE_KEY_JSON=$(cat "$PRIVATE_KEY_FILE" | sed ':a;N;$!ba;s/\n/\\n/g' | sed 's/"/\\"/g')
PUBLIC_KEY_JSON=$(cat "$PUBLIC_KEY_FILE" | sed ':a;N;$!ba;s/\n/\\n/g' | sed 's/"/\\"/g')

echo "✅ Chave Privada (formato JSON):"
echo "---"
echo "$PRIVATE_KEY_JSON"
echo "---"
echo ""
echo "✅ Chave Pública (formato JSON):"
echo "---"
echo "$PUBLIC_KEY_JSON"
echo "---"
echo ""
echo "📋 Copie os valores acima e substitua no JSON de configuração:"
echo "   - SUBSTITUIR_COM_PRIVATE_KEY_PEM_FORMATADO → valor da chave privada"
echo "   - SUBSTITUIR_COM_PUBLIC_KEY_PEM_FORMATADO → valor da chave pública"
echo ""
echo "💾 Valores também salvos em:"
echo "   - dfns-private-key-json.txt"
echo "   - dfns-public-key-json.txt"

# Salvar em arquivos
echo "$PRIVATE_KEY_JSON" > dfns-private-key-json.txt
echo "$PUBLIC_KEY_JSON" > dfns-public-key-json.txt

echo ""
echo "✅ Concluído!"

