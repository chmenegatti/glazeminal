// Visualizador de JSON/JWT do plugin fmt: árvore recolhível com busca.
(function () {
  'use strict';
  var T = GlzTree;
  var root = document.getElementById('tree');
  var jwt = document.getElementById('jwt');
  var q = document.getElementById('q');
  var current;

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  function copy(text, what, node) {
    glz.copy(text).then(function () { glz.toast(what + ' copiado'); });
    if (node) { node.classList.add('flash'); setTimeout(function () { node.classList.remove('flash'); }, 300); }
  }

  function scalar(v) {
    if (typeof v === 'string') return el('span', 'val str', JSON.stringify(v));
    if (typeof v === 'number') return el('span', 'val num', String(v));
    return el('span', 'val lit', String(v));
  }

  function render(v, parts, key, keep) {
    var path = T.pathOf(parts);
    if (keep && !keep.has(path)) return null;
    var node = el('div', 'node');
    var row = el('div', 'row');
    node.appendChild(row);
    var obj = v !== null && typeof v === 'object';
    if (obj) {
      var tw = el('span', 'tw', '▾');
      tw.addEventListener('click', function () {
        node.classList.toggle('closed');
        tw.textContent = node.classList.contains('closed') ? '▸' : '▾';
      });
      row.appendChild(tw);
    }
    if (key !== undefined) {
      var k = el('span', 'key', typeof key === 'number' ? String(key) : JSON.stringify(key));
      k.title = path;
      k.addEventListener('click', function () { copy(path, 'Caminho ' + path, k); });
      row.appendChild(k);
      row.appendChild(document.createTextNode(': '));
    }
    if (!obj) {
      var s = scalar(v);
      s.addEventListener('click', function () { copy(typeof v === 'string' ? v : JSON.stringify(v), 'Valor', s); });
      row.appendChild(s);
      return node;
    }
    var arr = Array.isArray(v);
    var n = arr ? v.length : Object.keys(v).length;
    var open = el('span', 'val meta', (arr ? '[' : '{') + ' ' + n + (n === 1 ? ' item' : ' itens') + ' ' + (arr ? ']' : '}'));
    open.addEventListener('click', function () { copy(JSON.stringify(v, null, 2), 'Valor', open); });
    row.appendChild(open);
    var kids = el('div', 'kids');
    node.appendChild(kids);
    if (arr) for (var i = 0; i < v.length; i++) { var c = render(v[i], parts.concat([i]), i, keep); if (c) kids.appendChild(c); }
    else for (var key2 in v) if (Object.prototype.hasOwnProperty.call(v, key2)) {
      var c2 = render(v[key2], parts.concat([key2]), key2, keep);
      if (c2) kids.appendChild(c2);
    }
    return node;
  }

  function draw() {
    root.textContent = '';
    if (current === undefined) return;
    var keep = T.filter(current, q.value);
    var t = render(current, [], undefined, keep);
    root.appendChild(t || el('p', 'hint', 'Nada casa com a busca.'));
  }

  function showJWT(d) {
    jwt.textContent = '';
    var dates = d.dates || {};
    var names = { exp: 'Expira', iat: 'Emitido', nbf: 'Vale a partir de' };
    var now = Date.now() / 1000;
    for (var k in names) if (dates[k] !== undefined) {
      var line = el('div', '', names[k] + ': ' + T.fmtDate(Number(dates[k])));
      if (k === 'exp' && Number(dates[k]) < now) { line.className = 'exp-past'; line.textContent += ' (expirado)'; }
      jwt.appendChild(line);
    }
    jwt.appendChild(el('div', 'meta', 'Assinatura não conferida.'));
  }

  glz.on('open', function (d) {
    if (!d || !d.kind) return;
    if (d.kind === 'jwt') {
      current = { header: d.header, payload: d.payload };
      showJWT(d);
      jwt.hidden = false;
    } else {
      current = d.value;
      jwt.hidden = true;
    }
    q.value = '';
    draw();
  });

  q.addEventListener('input', draw);
  q.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && q.value) { q.value = ''; draw(); e.preventDefault(); }
  });
  document.getElementById('copy-all').addEventListener('click', function () {
    if (current !== undefined) copy(JSON.stringify(current, null, 2), 'JSON formatado');
  });
})();
