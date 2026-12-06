# discoveryRural: guia da API para o front-end

Este guia descreve as rotas que o front-end consome e como usá-las nas telas. Cobre usuários, perfil (RF010), privilégios de pesquisador/administrador (RF011), avistamentos e animais. A rota de compartilhamento (`internal/compartilhar`) não está documentada aqui.

## 1. Convenções gerais

**Formato.** Corpos de requisição e resposta são JSON (`Content-Type: application/json`). As exceções são `POST /api/animal/create` (multipart) e `GET /api/animal/imagem` (imagem JPEG).

**Autenticação de usuário.** Depois do login ou cadastro, envie o token em toda chamada autenticada:

```
Authorization: Bearer <token>
```

O token vale 30 dias e não é renovado. Depois disso, o usuário precisa entrar de novo. O logout invalida o token na hora.

**Administrador.** As rotas de admin aceitam **uma das duas** formas:

- Token `Bearer` de um usuário com `papel: "admin"`. É o caminho normal do front.
- Cabeçalho `X-Admin-Key: <chave>`. É a chave de bootstrap do servidor, não deve ficar no front de produção.

**Erros.** Quase todas as rotas respondem erro neste formato:

```json
{ "erro": "mensagem para exibir" }
```

| Status | Significado |
|---|---|
| 400 | Dados inválidos (a mensagem diz qual regra falhou) |
| 401 | Sem token, token inválido/expirado ou sem permissão de admin |
| 404 | Recurso não encontrado |
| 405 | Método HTTP não permitido na rota |
| 409 | Conflito (e-mail/CPF/nome já cadastrado, solicitação já pendente) |
| 413 | Corpo grande demais (cadastro de animal) |
| 429 | Muitas requisições (limite por IP) |
| 500 | Erro interno |

Exceção: `GET /api/users/me/gamificacao` responde erros como texto simples (`Content-Type` não é JSON). Nessa rota, decida pelo **status**, sem fazer `resp.json()` em erro.

**Limites por IP.**

| Rotas | Limite |
|---|---|
| `POST /api/users/register` e `POST /api/users/login` (compartilhado) | 10 tentativas a cada 5 minutos |
| `POST /api/avistamento` | 1 registro a cada 10 segundos |

**CORS.** O back-end não configura CORS. Se o front rodar em outra origem (outro domínio ou porta), o navegador bloqueia as chamadas até o back-end liberar essa origem. Combine isso com quem cuida do back-end.

**Datas.** Campos de data (`data_hora`, `data_criacao`, `criado_em`) são strings geradas pelo banco, em UTC. Converta para o fuso do usuário na exibição.

## 2. Papéis e permissões

| Papel | Como se obtém | Pode |
|---|---|---|
| Visitante | sem token | Ver animais e mapa; registrar avistamento **anônimo** (sem XP) |
| `usuario` | cadastro | Tudo do visitante; registrar avistamento com XP; ver perfil; pedir elevação a pesquisador |
| `admin` | solicitação aprovada por outro admin | Validar/reprovar avistamentos, cadastrar/editar animais, decidir solicitações, ajustar reputação |

O campo `papel` vem dentro do objeto `usuario` (login, cadastro, `/me`, perfil). Use-o para mostrar ou esconder menus de admin. **Isso é só interface:** o servidor confere o papel em toda rota de admin.

Depois que uma solicitação é aprovada, o papel muda na hora no servidor. Chame `GET /api/users/me` de novo para atualizar o `papel` no front.

## 3. Usuários e sessão

### Objeto `usuario`

```json
{
  "id": 1,
  "nome_usuario": "felipe_01",
  "cpf": "***.982.247-**",
  "email": "felipe@exemplo.com",
  "data_criacao": "2026-11-30 12:00:00",
  "reputacao": 5,
  "xp": 120,
  "nivel": 2,
  "papel": "usuario"
}
```

O CPF sempre sai mascarado. `reputacao` vai de 0 a 10.

### `POST /api/users/register`

Corpo:

```json
{
  "nome_usuario": "felipe_01",
  "cpf": "529.982.247-25",
  "email": "felipe@exemplo.com",
  "senha": "senha-forte-123"
}
```

Regras: nome de usuário com 3 a 20 caracteres (letras, números e `_`); CPF válido (com ou sem pontuação); e-mail válido (guardado em minúsculas); senha com 8 a 72 caracteres.

Resposta **201**:

```json
{ "token": "<64 caracteres hex>", "usuario": { "...": "objeto usuario" } }
```

Erros: **400** (mensagem da regra violada), **409** (`Email já cadastrado`, `CPF já cadastrado`, `Nome de usuário já em uso`), **429**.

### `POST /api/users/login`

Corpo (`identificador` é o nome de usuário **ou** o e-mail):

```json
{ "identificador": "felipe_01", "senha": "senha-forte-123" }
```

Resposta **200**: igual ao cadastro (`token` e `usuario`). Erros: **401** `Credenciais inválidas`, **429**.

### `GET /api/users/me`

Só o cabeçalho `Authorization`. Resposta **200**: objeto `usuario`. Erro **401** `Não autorizado`.

### `POST /api/users/logout`

Só o cabeçalho `Authorization`. Resposta **200**: `{ "ok": true }`.

### `POST /api/users/reputacao` (admin)

Corpo `{ "id": 1, "delta": 0.5 }`. Soma `delta` à reputação, mantida entre 0 e 10. Resposta **200**: `{ "id": 1, "reputacao": 5.5 }`. Erro **404** se o usuário não existir.

## 4. Perfil e gamificação (RF010)

### Regras de XP e nível

| Evento | XP |
|---|---|
| Registrar um avistamento (logado) | +20 |
| Avistamento validado por pesquisador | +30 extras |
| Avistamento reprovado | estorno do XP obtido por ele |

| Nível | Nome | XP mínimo |
|---|---|---|
| 1 | Iniciante | 0 |
| 2 | Amador | 100 |
| 3 | Explorador | 250 |
| 4 | Naturalista | 500 |
| 5 | Guardião da Fauna | 1000 |

Conquistas (`codigo`):

| Código | Nome | Regra |
|---|---|---|
| `primeiro_avistamento` | Primeiro Avistamento | 1 registro |
| `olhar_cientifico` | Olhar Científico | 5 avistamentos validados |
| `catalogador_diverso` | Catalogador Diverso | 5 espécies diferentes registradas |
| `explorador_frequente` | Explorador Frequente | registros em 3 semanas consecutivas |

Uma conquista pode ser **revogada** se a reprovação de um avistamento fizer o usuário perder a condição. O front deve tratar `desbloqueada: false` como estado normal.

### `GET /api/users/me/perfil`

Rota principal da tela de perfil. Parâmetros de query opcionais, para o histórico de avistamentos: `limite` (1 a 100, padrão 20) e `offset` (padrão 0).

Resposta **200**:

```json
{
  "usuario": { "...": "objeto usuario" },
  "gamificacao": { "...": "ver /me/gamificacao abaixo" },
  "avistamentos": [
    {
      "id": 42,
      "animal_id": 1,
      "animal": "Coruja-buraqueira",
      "status": "validado",
      "local_nome": "Campus Dois Irmãos",
      "latitude": -8.0171,
      "longitude": -34.9477,
      "data_hora": "2026-11-30 12:00:00",
      "xp_ganho": 50
    }
  ]
}
```

- `status` do avistamento: `pendente`, `validado` ou `reprovado`.
- `xp_ganho` é o saldo de XP daquele avistamento (20 ao registrar, 50 se validado, 0 se reprovado e estornado).
- Os avistamentos vêm do mais novo para o mais antigo. Para paginar, aumente o `offset` de `limite` em `limite`; uma página com menos itens que o `limite` indica o fim.
- Só aparecem avistamentos registrados **com login**.

### `GET /api/users/me/gamificacao`

Mesmos dados do campo `gamificacao` acima, caso a tela só precise da barra de progresso.

```json
{
  "xp": 150,
  "progresso": {
    "nivel": { "numero": 2, "nome": "Amador", "xp_minimo": 100 },
    "proximo": { "numero": 3, "nome": "Explorador", "xp_minimo": 250 },
    "xp_no_nivel": 50,
    "xp_para_proximo": 150,
    "xp_faltante": 100,
    "percentual": 33
  },
  "conquistas": [
    {
      "codigo": "primeiro_avistamento",
      "nome": "Primeiro Avistamento",
      "descricao": "Realize o seu primeiro registro na plataforma.",
      "icone": "binoculars",
      "desbloqueada": true,
      "desbloqueada_em": "2026-11-30 12:00:00",
      "atual": 1,
      "meta": 1
    }
  ],
  "historico": [
    {
      "id": 7,
      "avistamento_id": 42,
      "tipo": "REGISTRO",
      "pontos": 20,
      "criado_em": "2026-11-30 12:00:00"
    }
  ]
}
```

- No nível máximo, `proximo` não vem no JSON e `percentual` é 100.
- `historico` traz as últimas 20 movimentações de XP. `tipo`: `REGISTRO`, `VALIDACAO` ou `ESTORNO` (pontos negativos, com `motivo` opcional).
- `atual` e `meta` servem para barras de progresso por conquista (por exemplo, 3/5).
- `desbloqueada_em` só vem quando `desbloqueada` é `true`.
- `icone` é um nome (`binoculars`, `microscope`, `paw`, `calendar`). O mapeamento para o ícone visual fica a cargo do front.

## 5. Privilégios de pesquisador (RF011)

Fluxo: o usuário envia uma solicitação com um comprovante, um admin confere e aprova ou rejeita. Quem aprova vira `admin` e passa a moderar. O servidor **não valida** o comprovante sozinho: um admin humano precisa abrir o link ou conferir o e-mail.

### `POST /api/users/me/solicitar-pesquisador`

Requer login. Corpo:

```json
{
  "instituicao": "UFRPE",
  "comprovante": "http://lattes.cnpq.br/0000000000000000"
}
```

`instituicao` aceita 2 a 120 caracteres e `comprovante` 5 a 300 (link do Lattes/ORCID ou e-mail institucional).

Resposta **201**: `{ "ok": true }`.

Erros: **400** (campos fora das regras), **401**, **409** (`Você já tem uma solicitação pendente` ou `Você já é administrador`).

### `GET /api/admin/solicitacoes` (admin)

Query opcional `status`: `pendente` (padrão), `aprovada` ou `rejeitada`. Resposta **200**:

```json
[
  {
    "id": 1,
    "usuario_id": 7,
    "nome_usuario": "maria_bio",
    "instituicao": "UFRPE",
    "comprovante": "http://lattes.cnpq.br/0000000000000000",
    "status": "pendente",
    "data_criacao": "2026-11-30 12:00:00"
  }
]
```

### `POST /api/admin/solicitacoes/decidir` (admin)

Corpo `{ "id": 1, "aprovar": true }` (use `false` para rejeitar). Resposta **200**: `{ "ok": true }`. Erro **404** se a solicitação não existe ou já foi decidida.

## 6. Avistamentos

Status de um avistamento: `pendente` (ao nascer), `validado`, `reprovado`. Avistamentos `reprovado` somem do mapa; os `pendente` continuam aparecendo.

### `POST /api/avistamento`

Corpo:

```json
{
  "animal_id": 1,
  "latitude": -8.0171,
  "longitude": -34.9477,
  "precisao": 12.5,
  "local_nome": "Campus Dois Irmãos"
}
```

Regras: `animal_id`, `latitude` e `longitude` são obrigatórios; latitude entre -90 e 90, longitude entre -180 e 180; `precisao` (opcional) entre 0 e 100000; `local_nome` é opcional e é cortado em 120 caracteres.

**Envie o token sempre que o usuário estiver logado.** Com token, o avistamento entra no histórico dele e rende XP. Sem token, o registro é anônimo e não rende XP. Não envie `usuario_id`: o servidor define o autor pelo token.

Resposta **201**:

```json
{
  "id": 42,
  "animal_id": 1,
  "gamificacao": {
    "xp_ganho": 20,
    "xp_total": 140,
    "nivel_anterior": { "numero": 2, "nome": "Amador", "xp_minimo": 100 },
    "nivel_atual": { "numero": 2, "nome": "Amador", "xp_minimo": 100 },
    "subiu_de_nivel": false,
    "desceu_de_nivel": false,
    "conquistas_desbloqueadas": [],
    "conquistas_revogadas": []
  }
}
```

`gamificacao` só vem quando o usuário estava logado. Use-o para mostrar o aviso de "+20 XP", "subiu de nível" e as conquistas novas (`conquistas_desbloqueadas` traz `codigo`, `nome`, `descricao` e `icone`).

Erros: **400** (`animal_id obrigatório`, `latitude e longitude obrigatórias`, `coordenadas fora do intervalo válido`, `precisão inválida`), **404** (`Animal não encontrado`), **429** (`Muitos avistamentos seguidos, aguarde alguns segundos`).

### `GET /api/avistamento?id=42`

Resposta **200**:

```json
{
  "id": 42,
  "animal_id": 1,
  "usuario_id": 7,
  "status": "pendente",
  "latitude": -8.0171,
  "longitude": -34.9477,
  "precisao": 12.5,
  "local_nome": "Campus Dois Irmãos",
  "data_hora": "2026-11-30 12:00:00"
}
```

`usuario_id` não vem em avistamentos anônimos, e `precisao` pode ser `null`. Erros: **400** (`id` inválido), **404**.

### `GET /api/avistamentos?animal_id=1`

Pontos para o mapa, agrupados por animal. Sem `animal_id`, devolve todos os animais. Resposta **200**:

```json
[
  { "animal_id": 1, "avistamentos": [[-34.9477, -8.0171], [-34.95, -8.02]] }
]
```

**Atenção à ordem dos pares: `[longitude, latitude]`.** Várias bibliotecas de mapa esperam `[lat, lng]`, então inverta ao usar (por exemplo, no Leaflet). Animais sem avistamentos aparecem com lista vazia. Se `animal_id` não existir, a resposta é **404**. A lista é limitada a 1000 pontos no total.

### `POST /api/avistamento/validar` (admin)

Corpo `{ "id": 42 }`. Marca como `validado` e dá +30 XP ao autor.

```json
{ "id": 42, "status": "validado", "gamificacao": { "...": "mesmo formato do registro" } }
```

`gamificacao` aqui descreve o impacto **no autor** do avistamento (não em quem validou) e some se o avistamento era anônimo. Erros: **400** (já reprovado/estornado, ou o admin tentou moderar o próprio avistamento), **404**.

### `POST /api/avistamento/reprovar` (admin)

Corpo `{ "id": 42, "motivo": "Foto não corresponde à espécie" }` (`motivo` é opcional). Marca como `reprovado` e estorna o XP do autor.

```json
{ "id": 42, "status": "reprovado", "gamificacao": { "...": "pode trazer conquistas_revogadas" } }
```

## 7. Animais

### Objeto `animal`

```json
{
  "id": 1,
  "nome_popular": "Coruja-buraqueira",
  "nome_cientifico": "Athene cunicularia",
  "breve_descricao": "Pequena coruja de hábitos terrestres.",
  "estado_conservacao": "Pouco preocupante",
  "habito": "Diurno/Crepuscular",
  "vocalizacao_postura": "Emite chamados agudos e balança a cabeça.",
  "peconhento": false,
  "aviso_seguranca": "Nunca tente manipular...",
  "protocolo_incidente": "Manter distância segura e isolar a área.",
  "contatos_resgate": "193 / Setor Ambiental",
  "raridade": 2,
  "bitmap_id": 18,
  "imagem_url": "/api/animal/imagem?id=1"
}
```

`raridade` vai de 1 (muito comum) a 5 (muito raro). `bitmap_id` é a soma de bits das características do animal (no alto = 1, no chão = 2, na água = 4, ave = 8, coruja = 16, cágado = 32, lagarto = 64, cobra = 128, mamífero = 256).

### Rotas de leitura (públicas)

| Rota | Resposta |
|---|---|
| `GET /api/animais` | Lista de `animal` completos, cada um com `avistamentos: [{ "longitude": ..., "latitude": ... }]` |
| `GET /api/animais/resumo` | `[{ "id", "nome_popular", "breve_descricao", "imagem_url" }]` (para listagens) |
| `GET /api/animais/ids` | `[1, 2, 3]` |
| `GET /api/animal?id=1` | Objeto `animal` (sem lista de avistamentos). **400** se `id` for inválido, **404** se não existir |
| `GET /api/animal/imagem?id=1` | Imagem `image/jpeg` de 450x600 (use direto em `<img src>`) |

Observação: em `/api/animais`, os pontos de avistamento são **objetos** `{longitude, latitude}`, e em `/api/avistamentos` são **pares** `[longitude, latitude]`.

### `POST /api/animal/create` (admin)

Formulário `multipart/form-data`. Campos:

| Campo | Regra |
|---|---|
| `nome_popular` | obrigatório, até 100 caracteres |
| `nome_cientifico` | até 100 |
| `breve_descricao` | até 500 |
| `estado_conservacao`, `habito` | até 100 |
| `vocalizacao_postura`, `aviso_seguranca`, `protocolo_incidente` | até 500 |
| `contatos_resgate` | até 300 |
| `peconhento` | `on`, `true` ou `1` para verdadeiro |
| `raridade` | obrigatório, de 1 a 5 |
| `bitmap_id` | inteiro >= 0 (padrão 0) |
| `imagem` | arquivo JPEG/PNG (opcional; sem arquivo entra uma imagem padrão verde) |
| `admin_key` | opcional; só se não usar cabeçalho |

A autorização vem do token de admin (`Authorization: Bearer`), do cabeçalho `X-Admin-Key` ou do campo `admin_key`.

Envie `Accept: application/json` para receber **201** com `{ "id": 3 }`. Sem esse cabeçalho, o servidor responde um redirecionamento 303 para `/` (comportamento pensado para o formulário HTML). Erros: **400** (validação), **401**, **413** (corpo acima de 12 MiB).

### `PATCH /api/animal/update?id=1` (admin)

Também aceita `PUT`. Edição parcial: envie apenas os campos que mudam, com os mesmos nomes e regras do cadastro.

```json
{ "habito": "Noturno", "raridade": 4 }
```

Resposta **200**: o animal atualizado, no formato de `/api/animais` (com `avistamentos`). Erros: **400** (nenhum campo enviado ou regra violada), **401**, **404**.

## 8. Receitas para o front

### Cliente HTTP único

```js
const TOKEN_KEY = "token";

export async function api(url, { metodo = "GET", corpo, auth = true } = {}) {
  const headers = { "Content-Type": "application/json" };
  const token = localStorage.getItem(TOKEN_KEY);
  if (auth && token) headers.Authorization = `Bearer ${token}`;

  const resp = await fetch(url, {
    method: metodo,
    headers,
    body: corpo ? JSON.stringify(corpo) : undefined,
  });

  if (resp.status === 401 && auth && token) {
    localStorage.removeItem(TOKEN_KEY); // token expirado/invalidado
    location.href = "/login";
    return;
  }

  const dados = await resp.json().catch(() => null);
  if (!resp.ok) throw { status: resp.status, mensagem: dados?.erro ?? "Erro inesperado" };
  return dados;
}
```

### Login e sessão

```js
export async function entrar(identificador, senha) {
  const { token, usuario } = await api("/api/users/login", {
    metodo: "POST", corpo: { identificador, senha }, auth: false,
  });
  localStorage.setItem(TOKEN_KEY, token);
  return usuario; // já traz xp, nivel e papel
}

export async function sair() {
  try { await api("/api/users/logout", { metodo: "POST" }); } catch {}
  localStorage.removeItem(TOKEN_KEY);
  location.href = "/login";
}
```

### Tela de perfil (RF010)

```js
const { usuario, gamificacao, avistamentos } = await api("/api/users/me/perfil?limite=20&offset=0");

// Barra de nível
const p = gamificacao.progresso;
nome.textContent = usuario.nome_usuario;
nivel.textContent = `Nível ${p.nivel.numero}: ${p.nivel.nome}`;
barra.style.width = `${p.percentual}%`;
texto.textContent = p.proximo
  ? `${gamificacao.xp} XP (faltam ${p.xp_faltante} para ${p.proximo.nome})`
  : `${gamificacao.xp} XP (nível máximo)`;
```

Para a tela, use `usuario` para os dados cadastrais, `gamificacao.progresso` para o nível, `gamificacao.conquistas` para as insígnias (mostre as bloqueadas em cinza com `atual/meta`) e `avistamentos` para o histórico.

### Registrar avistamento e mostrar a recompensa

```js
try {
  const r = await api("/api/avistamento", {
    metodo: "POST",
    corpo: { animal_id, latitude, longitude, precisao, local_nome },
  });
  if (r.gamificacao) {
    aviso(`+${r.gamificacao.xp_ganho} XP`);
    if (r.gamificacao.subiu_de_nivel) aviso(`Subiu para ${r.gamificacao.nivel_atual.nome}!`);
    r.gamificacao.conquistas_desbloqueadas.forEach(c => aviso(`Conquista: ${c.nome}`));
  }
} catch (e) {
  if (e.status === 429) aviso("Aguarde alguns segundos para registrar outro avistamento.");
  else aviso(e.mensagem);
}
```

### Menu e telas de admin (RF011)

```js
const eu = await api("/api/users/me");
if (eu.papel === "admin") mostrarMenuAdmin();
```

Telas sugeridas e as rotas de cada uma:

| Tela | Rotas |
|---|---|
| "Quero ser pesquisador" (usuário comum) | `POST /api/users/me/solicitar-pesquisador` |
| Solicitações pendentes (admin) | `GET /api/admin/solicitacoes`, `POST /api/admin/solicitacoes/decidir` |
| Moderação de avistamentos (admin) | `GET /api/avistamento?id=`, `POST /api/avistamento/validar`, `POST /api/avistamento/reprovar` |
| Catálogo de fauna (admin) | `POST /api/animal/create`, `PATCH /api/animal/update?id=` |

Depois de aprovar uma solicitação, o usuário aprovado precisa recarregar o `GET /api/users/me` para ver o `papel: "admin"` e liberar o menu.

Limitação atual: não existe rota para **listar avistamentos pendentes**. A tela de moderação precisa receber o `id` de outro lugar (por exemplo, o mapa) até esse endpoint existir.

### Cuidados

- Não monte HTML com texto vindo do servidor via `innerHTML`: nomes de usuário, locais e descrições são texto livre. Use `textContent`.
- Não guarde a `ADMIN_KEY` no código do front. O fluxo de admin do dia a dia deve usar o token de um usuário com `papel: "admin"`.
- Trate 401 em qualquer rota autenticada como "sessão acabou" e leve o usuário ao login.
- Trate 429 mostrando a mensagem recebida em `erro`.
