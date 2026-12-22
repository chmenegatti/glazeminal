// csv.js: CSV/TSV (RFC 4180) para a tabela do plugin csv-table
var GlzCsv = (function () {
  'use strict';

  var DELIMS = [',', '\t', ';', '|'];

  // separador: o que aparece mais, e o mesmo tanto, nas 5 primeiras linhas
  // (fora de aspas); empate fica com a vírgula
  function guess(text) {
    var lines = [], cur = '', q = false;
    for (var i = 0; i < text.length && lines.length < 5; i++) {
      var ch = text[i];
      if (ch === '"') q = !q;
      if (ch === '\n' && !q) { lines.push(cur); cur = ''; } else if (!q) cur += ch;
    }
    if (cur && lines.length < 5) lines.push(cur);
    var best = ',', bestScore = 0;
    DELIMS.forEach(function (d) {
      var counts = lines.map(function (l) { return l.split(d).length - 1; });
      var min = Math.min.apply(null, counts), same = counts.every(function (c) { return c === counts[0]; });
      var score = same ? min * 1000 : min;
      if (score > bestScore) { best = d; bestScore = score; }
    });
    return best;
  }

  function parse(text, delim) {
    var d = delim || guess(text), rows = [], row = [], field = '', i = 0, n = text.length, line = 1;
    var any = false; // a linha tem algo (para não criar linha vazia no fim)
    while (i < n) {
      var ch = text[i];
      if (ch === '"' && field === '') {
        var start = line, j = i + 1, buf = '';
        for (;;) {
          var k = text.indexOf('"', j);
          if (k < 0) return { error: 'aspas abertas na linha ' + start };
          buf += text.slice(j, k);
          if (text[k + 1] === '"') { buf += '"'; j = k + 2; continue; }
          i = k + 1;
          break;
        }
        for (var c = 0; c < buf.length; c++) if (buf[c] === '\n') line++;
        field = buf;
        any = true;
        continue;
      }
      if (ch === d) { row.push(field); field = ''; any = true; i++; continue; }
      if (ch === '\r' && text[i + 1] === '\n') { i++; continue; }
      if (ch === '\n') { row.push(field); rows.push(row); row = []; field = ''; any = false; line++; i++; continue; }
      // trecho comum até o próximo caractere especial
      var e = i;
      while (e < n && text[e] !== d && text[e] !== '\n' && text[e] !== '\r' && text[e] !== '"') e++;
      if (e === i) { field += ch; e = i + 1; } else field += text.slice(i, e);
      any = true;
      i = e;
    }
    if (any || row.length) { row.push(field); rows.push(row); }
    return { rows: rows, delim: d };
  }

  var NUM = /^\s*-?(\d+([.,]\d+)?|[.,]\d+)\s*$/;
  function num(s) { return Number(s.trim().replace(',', '.')); }

  function sort(rows, col, desc, header) {
    if (header === undefined) header = true;
    var head = header ? rows.slice(0, 1) : [], body = rows.slice(header ? 1 : 0);
    body.sort(function (a, b) {
      var x = a[col] || '', y = b[col] || '', r;
      if (NUM.test(x) && NUM.test(y)) r = num(x) - num(y);
      else r = x.localeCompare(y, 'pt-BR', { numeric: true });
      return desc ? -r : r;
    });
    return head.concat(body);
  }

  function width(rows) { return rows.reduce(function (m, r) { return Math.max(m, r.length); }, 0); }
  function names(rows, header) {
    var w = width(rows), out = [];
    for (var i = 0; i < w; i++) out.push(header && rows[0] && rows[0][i] !== undefined ? rows[0][i] : 'col' + (i + 1));
    return out;
  }

  function toJSON(rows, header) {
    if (!header) return JSON.stringify(rows, null, 2);
    var cols = names(rows, true);
    return JSON.stringify(rows.slice(1).map(function (r) {
      var o = {};
      cols.forEach(function (c, i) { o[c] = r[i] === undefined ? '' : r[i]; });
      return o;
    }), null, 2);
  }

  function toMarkdown(rows, header) {
    var cols = names(rows, header), body = header ? rows.slice(1) : rows;
    function cell(s) { return (s === undefined ? '' : s).replace(/\|/g, '\\|').replace(/\r?\n/g, ' '); }
    function line(r) { return '| ' + cols.map(function (_, i) { return cell(r[i]); }).join(' | ') + ' |'; }
    return [line(cols), '| ' + cols.map(function () { return '---'; }).join(' | ') + ' |'].concat(body.map(line)).join('\n');
  }

  return { parse: parse, sort: sort, toJSON: toJSON, toMarkdown: toMarkdown, names: names, width: width };
})();
