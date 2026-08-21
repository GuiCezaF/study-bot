# Bot de Estudos

Gera uma nota de estudo estruturada a partir de um único envio do dono no Telegram, e a disponibiliza no Drive para consulta no Obsidian.

## Language

**Envio**:
A unidade de conteúdo que o dono entrega de uma vez e que gera exatamente uma Nota de Estudo. É uma mensagem isolada (texto, foto ou áudio) ou um Álbum. Só um Envio é processado por vez.
_Avoid_: aula, conteúdo, captura, sessão, mensagem

**Áudio**:
Fala do dono, como nota de voz ou arquivo de áudio, tratada como um Envio. Substitui a digitação; não é gravação da aula. O texto intermediário da fala não é um artefato — só a Nota de Estudo persiste.
_Avoid_: gravação, aula, ditado, transcrição

**Álbum**:
Um grupo de fotos que o dono envia junto no Telegram. Conta como um único Envio: as fotos são interpretadas em conjunto. Vídeo no mesmo grupo não faz parte do Envio; fotos enviadas uma a uma, sem agrupamento, são Envios distintos.
_Avoid_: sessão, galeria, lote

**Nota de Estudo**:
O artefato Markdown gerado a partir de um Envio, contendo as seções de resumo, conceitos-chave, exercícios e resoluções.
_Avoid_: resumo (nome de uma seção interna, não do artefato), material de estudo, arquivo

**Provedor**:
Uma das IAs intercambiáveis que gera a Nota de Estudo: Claude, GPT ou Gemini. O dono escolhe um Provedor ativo, válido para todo Envio até a próxima troca.
_Avoid_: modelo, LLM, engine, API

**Dono**:
A única pessoa autorizada a usar o bot, identificada pelo ID numérico da conta no Telegram. Quem não é o dono recebe recusa curta e o Envio não é processado.
_Avoid_: usuário, aluno, cliente

**Drive**:
A pasta na conta Google do dono onde a Nota de Estudo fica disponível para o Obsidian. Cópia local no servidor não é o destino.
_Avoid_: vault, cofre, disco
