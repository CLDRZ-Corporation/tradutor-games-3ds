# Oficina 3DS

Aplicador experimental de tradução com interface web local. O primeiro jogo compatível é Persona Q2 europeu (00040000001D7600), com tradução parcial PT-BR 0.14. O programa aplica edições já preparadas. Cada novo jogo precisa de suporte específico.

## Windows x64

1. Extraia o pacote privado completo. A versão compilada com a opção bundle inclui a tradução. Compilações padrão precisam do ptbr.json junto ao executável.
2. Abra o executável e mantenha o terminal aberto. Se o navegador não abrir, copie o endereço exibido. Use Edge ou Chrome para escolher o destino. Outros navegadores usam o download padrão.
3. Arraste o ZIP de patch do Zeta 0.13, o data.cpk original ou uma cópia própria descriptografada. Há suporte experimental a APP, CXI, 3DS, CCI e CIA com o jogo na primeira partição ou conteúdo e RomFS padrão. Um ZIP pode conter um único candidato. Limite de 8 GiB por entrada. Reserve espaço para o arquivo, a extração, o CPK e o resultado, até cinco vezes o tamanho descompactado.
4. Escolha o emulador e salve com um nome novo. O ZIP contém o data.cpk modificado e pode ser grande. Guarde-o para uso pessoal.
5. No Zeta, transfira o ZIP ao iPad e use **Importar Patch do Jogo**. Reinicie o jogo. Se necessário, selecione inglês como idioma do sistema emulado. No Azahar, faça backup do mod anterior e extraia o ZIP na pasta de usuário que contém load.
6. Feche o terminal para encerrar. Os temporários são removidos ao concluir a operação. Interrupções forçadas podem deixar pastas Oficina3DS- na pasta temporária.

## Desenvolvimento

Use Go 1.24 ou superior em 64 bits. Execute na raiz do projeto.

```sh
go test ./...
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o Oficina3DS.exe .
```

O manifesto privado ptbr.json da Oficina PQ2 0.14 fica fora deste repositório. Para uma compilação pessoal com os dados incorporados, coloque o manifesto na pasta do projeto e adicione -tags bundle ao comando go build. Guarde o binário em local privado. Ele associa caminhos internos em minúsculas a Before e After (SHA-256 hexadecimal) e Edits (At em bytes e Data em base64). A versão atual espera 1.209 entradas. Para testes de integração opcionais, defina MANIFEST com o caminho do JSON e FIXTURE com a pasta que contém test.cpk e RomFS/data.cpk simulados compatíveis. Defina também PREVIOUS com o manifesto 0.13 para testar a atualização pelo ZIP anterior. Execute go test -v ./... para conferir as duas saídas.

O serviço usa 127.0.0.1, porta dinâmica e endereço aleatório. Não exponha essa porta na rede. Use arquivos de origem confiável. Mantenha jogos, traduções privadas, saves e chaves fora do Git. Os testes sintéticos não comprovam compatibilidade no console ou emulador.

## Próximas etapas

- Validar a instalação no Zeta e no Azahar e registrar falhas com região, versão, cena e texto.
- Revisar trechos em inglês, imagens e limites de texto de PQ2.
- Separar os perfis por jogo e versão, com extração de textos, glossário e revisão de traduções assistidas.
- Avaliar processamento independente no navegador e reconstrução de imagens por formato.

## Leitor 2

O diagnóstico local lê até 1.032 bytes dos cabeçalhos em CIA e 3DS antes de pedir um destino. R01 indica RomFS ausente ou curto, R02 indica tamanho incompatível com o arquivo, R03 indica provável criptografia e R04 indica ausência de IVFC apesar do sinalizador de dados abertos. Um cabeçalho válido ainda depende da conferência do CPK. Para ZIP a análise interna ocorre após extrair. O leitor não descriptografa arquivos.

Execute `node check.test.js` com Node 20+ para testar os diagnósticos. Para gerar a página independente, substitua o marcador /*CHECK*/ em diagnostico.html pelo conteúdo de check.js. O executável incorpora a mesma rotina ao compilar.

## Prévia 0.14

A atualização usa hashes para reconhecer a edição 0.13. Previous identifica a entrada traduzida anteriormente e Upgrade contém as diferenças necessárias para chegar ao mesmo resultado do original. A opção de coleta extrai recursos gráficos de pastas específicas para revisão local. O arquivo de coleta não serve para instalar a tradução.

O lote revisa textos e rótulos da loja, do menu e da batalha. A conferência individual de cada arquivo aceita a origem EUR, a revisão anterior conhecida ou a versão de destino. O pacote inclui cópias internas da loja, do menu principal e da fusão. Inclui ajustes no mapa e traduções assistidas por máquina. Ainda há conteúdo em inglês, inclusive elementos gráficos. Testes realizados em pacotes simulados.

O campo Length indica o tamanho final em bytes das entradas redimensionadas. A Oficina confere os hashes individuais, atualiza FileSize, ExtractSize e FileOffset conforme necessário e verifica o pacote gerado. A atualização procura cópias idênticas em arquivos ARC de pastas pack. A revisão inclui tradução automática e requer validação visual no emulador.
