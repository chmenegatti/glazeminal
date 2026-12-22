// status.js: tabela dos códigos de status HTTP (RFC 9110 e registros da IANA)
var GlzHttp = (function () {
  'use strict';
  var raw = [
    [100, 'Continue', 'Cabeçalhos recebidos; o cliente pode mandar o corpo.'],
    [101, 'Switching Protocols', 'O servidor aceitou trocar de protocolo (ex.: para websocket).'],
    [102, 'Processing', 'WebDAV: pedido recebido e ainda em processamento.'],
    [103, 'Early Hints', 'Dicas antecipadas (Link) antes da resposta final.'],
    [200, 'OK', 'Deu certo; o corpo traz o resultado.'],
    [201, 'Created', 'Recurso criado; Location costuma dizer onde.'],
    [202, 'Accepted', 'Pedido aceito para processar depois, sem resultado ainda.'],
    [203, 'Non-Authoritative Information', 'Deu certo, mas um proxy alterou a resposta.'],
    [204, 'No Content', 'Deu certo e não há corpo na resposta.'],
    [205, 'Reset Content', 'Deu certo; o cliente deve limpar o formulário.'],
    [206, 'Partial Content', 'Só o trecho pedido em Range.'],
    [207, 'Multi-Status', 'WebDAV: vários resultados num corpo XML.'],
    [208, 'Already Reported', 'WebDAV: membro já listado antes nesta resposta.'],
    [226, 'IM Used', 'Resposta com manipulação de instância (delta).'],
    [300, 'Multiple Choices', 'Há mais de uma representação para escolher.'],
    [301, 'Moved Permanently', 'Mudou de endereço para sempre; ver Location.'],
    [302, 'Found', 'Redirecionamento temporário; ver Location.'],
    [303, 'See Other', 'Buscar o resultado com GET em Location.'],
    [304, 'Not Modified', 'A cópia em cache ainda vale.'],
    [305, 'Use Proxy', 'Obsoleto: usar o proxy indicado.'],
    [307, 'Temporary Redirect', 'Redirecionamento temporário mantendo método e corpo.'],
    [308, 'Permanent Redirect', 'Redirecionamento permanente mantendo método e corpo.'],
    [400, 'Bad Request', 'Pedido malformado ou inválido.'],
    [401, 'Unauthorized', 'Falta autenticação ou ela não vale.'],
    [402, 'Payment Required', 'Reservado; alguns serviços usam para cobrança.'],
    [403, 'Forbidden', 'Autenticado ou não, o acesso é proibido.'],
    [404, 'Not Found', 'Recurso não encontrado.'],
    [405, 'Method Not Allowed', 'Método não permitido neste recurso; ver Allow.'],
    [406, 'Not Acceptable', 'Nenhuma representação atende ao Accept.'],
    [407, 'Proxy Authentication Required', 'O proxy exige autenticação.'],
    [408, 'Request Timeout', 'O servidor cansou de esperar o pedido.'],
    [409, 'Conflict', 'Conflito com o estado atual do recurso.'],
    [410, 'Gone', 'O recurso existiu e foi removido de vez.'],
    [411, 'Length Required', 'Falta o Content-Length.'],
    [412, 'Precondition Failed', 'Uma pré-condição (If-Match etc.) falhou.'],
    [413, 'Content Too Large', 'Corpo do pedido grande demais.'],
    [414, 'URI Too Long', 'Endereço longo demais.'],
    [415, 'Unsupported Media Type', 'Content-Type não suportado.'],
    [416, 'Range Not Satisfiable', 'O trecho pedido em Range não existe.'],
    [417, 'Expectation Failed', 'O Expect do pedido não pode ser atendido.'],
    [418, "I'm a teapot", 'Sou um bule de chá (piada da RFC 2324).'],
    [421, 'Misdirected Request', 'Pedido foi para um servidor que não responde por ele.'],
    [422, 'Unprocessable Content', 'Sintaxe certa, mas conteúdo não processável (validação).'],
    [423, 'Locked', 'WebDAV: recurso travado.'],
    [424, 'Failed Dependency', 'WebDAV: falhou porque outro pedido falhou.'],
    [425, 'Too Early', 'Pedido pode ser repetido; o servidor não arrisca.'],
    [426, 'Upgrade Required', 'É preciso trocar de protocolo; ver Upgrade.'],
    [428, 'Precondition Required', 'O servidor exige pedido condicional.'],
    [429, 'Too Many Requests', 'Pedidos demais; esperar (ver Retry-After).'],
    [431, 'Request Header Fields Too Large', 'Cabeçalhos grandes demais.'],
    [451, 'Unavailable For Legal Reasons', 'Indisponível por motivo legal.'],
    [500, 'Internal Server Error', 'Erro inesperado no servidor.'],
    [501, 'Not Implemented', 'O servidor não implementa o método.'],
    [502, 'Bad Gateway', 'O gateway recebeu resposta inválida do servidor de trás.'],
    [503, 'Service Unavailable', 'Servidor indisponível (sobrecarga ou manutenção).'],
    [504, 'Gateway Timeout', 'O servidor de trás não respondeu a tempo.'],
    [505, 'HTTP Version Not Supported', 'Versão do HTTP não suportada.'],
    [506, 'Variant Also Negotiates', 'Erro de configuração na negociação de conteúdo.'],
    [507, 'Insufficient Storage', 'WebDAV: sem espaço para guardar.'],
    [508, 'Loop Detected', 'WebDAV: laço infinito detectado.'],
    [510, 'Not Extended', 'Faltam extensões exigidas no pedido.'],
    [511, 'Network Authentication Required', 'A rede exige login (portal cativo).']
  ];
  var list = raw.map(function (r) { return { code: r[0], name: r[1], desc: r[2] }; });

  function fold(s) { return s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase(); }

  // código exato (achado no meio do texto, ex.: "HTTP/1.1 429 ..."),
  // prefixo ("50"), classe ("4xx") ou palavras no nome e na descrição
  function find(q) {
    q = q.trim();
    if (!q) return list.slice();
    var m = /^([1-5])xx$/i.exec(q);
    if (m) return list.filter(function (s) { return String(s.code)[0] === m[1]; });
    if (/^\d{1,3}$/.test(q)) return list.filter(function (s) { return String(s.code).indexOf(q) === 0; });
    var code = /(?:^|\D)([1-5]\d\d)(?:\D|$)/.exec(q);
    if (code) {
      var hit = list.filter(function (s) { return s.code === +code[1]; });
      if (hit.length) return hit;
    }
    var words = fold(q).split(/\s+/);
    return list.filter(function (s) {
      var t = fold(s.code + ' ' + s.name + ' ' + s.desc);
      return words.every(function (w) { return t.indexOf(w) >= 0; });
    });
  }

  return { list: list, find: find };
})();
