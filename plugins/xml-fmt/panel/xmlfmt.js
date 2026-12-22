// xmlfmt.js: formata, compacta e confere XML (tokenizador nosso: sem
// DOMParser, para dar a linha do erro e não mexer em nada do texto)
var GlzXml = (function () {
  'use strict';

  // tokens: {k: 'pi'|'comment'|'cdata'|'doctype'|'open'|'self'|'close'|'text', raw, name, line}
  function tokenize(s) {
    var toks = [], i = 0, n = s.length, line = 1, seen = 0;
    function lineAt(p) {
      for (; seen < p; seen++) if (s.charCodeAt(seen) === 10) line++;
      return line;
    }
    function fail(p, msg) { return { error: 'linha ' + lineAt(p) + ': ' + msg }; }
    function until(p, end) { var k = s.indexOf(end, p); return k < 0 ? -1 : k + end.length; }
    while (i < n) {
      var lt = s.indexOf('<', i);
      if (lt < 0) lt = n;
      if (lt > i) { toks.push({ k: 'text', raw: s.slice(i, lt), line: lineAt(i) }); i = lt; continue; }
      var e, k;
      if (s.startsWith('<?', i)) { e = until(i, '?>'); k = 'pi'; }
      else if (s.startsWith('<!--', i)) { e = until(i, '-->'); k = 'comment'; }
      else if (s.startsWith('<![CDATA[', i)) { e = until(i, ']]>'); k = 'cdata'; }
      else if (s.startsWith('<!', i)) {
        k = 'doctype';
        e = -1;
        for (var j = i + 2, depth = 0, q = ''; j < n; j++) {
          var c = s[j];
          if (q) { if (c === q) q = ''; continue; }
          if (c === '"' || c === "'") q = c;
          else if (c === '[') depth++;
          else if (c === ']') depth--;
          else if (c === '>' && depth <= 0) { e = j + 1; break; }
        }
      } else {
        // tag: '>' fora de aspas fecha; '<' fora de aspas antes disso é erro
        e = -1;
        for (var t = i + 1, qq = ''; t < n; t++) {
          var ch = s[t];
          if (qq) { if (ch === qq) qq = ''; continue; }
          if (ch === '"' || ch === "'") qq = ch;
          else if (ch === '<') break;
          else if (ch === '>') { e = t + 1; break; }
        }
        if (e < 0) return fail(i, 'tag malformada');
        var raw = s.slice(i, e), close = raw[1] === '/';
        var m = /^<\/?([^\s\/>]+)/.exec(raw);
        if (!m) return fail(i, 'tag malformada');
        k = close ? 'close' : /\/\s*>$/.test(raw) ? 'self' : 'open';
        if (close && !/^<\/[^\s\/>]+\s*>$/.test(raw)) return fail(i, 'tag malformada');
        toks.push({ k: k, raw: raw, name: m[1], line: lineAt(i) });
        i = e;
        continue;
      }
      if (e < 0) return fail(i, 'tag malformada');
      toks.push({ k: k, raw: s.slice(i, e), line: lineAt(i) });
      i = e;
    }
    // confere o aninhamento
    var stack = [];
    for (var x = 0; x < toks.length; x++) {
      var tk = toks[x];
      if (tk.k === 'open') stack.push(tk);
      else if (tk.k === 'close') {
        var top = stack.pop();
        if (!top) return { error: 'linha ' + tk.line + ': </' + tk.name + '> sem abertura' };
        if (top.name !== tk.name) return { error: 'linha ' + tk.line + ': esperava </' + top.name + '>, veio </' + tk.name + '>' };
      }
    }
    if (stack.length) { var o = stack[stack.length - 1]; return { error: 'linha ' + o.line + ': <' + o.name + '> não fechada' }; }
    return { toks: toks.filter(function (t2) { return t2.k !== 'text' || t2.raw.trim() !== ''; }) };
  }

  function format(text, indent) {
    var r = tokenize(text);
    if (r.error) return r;
    var t = r.toks, out = [], depth = 0, pad = ' '.repeat(indent);
    function put(s) { out.push(pad.repeat(depth) + s); }
    for (var i = 0; i < t.length; i++) {
      var tk = t[i];
      if (tk.k === 'open') {
        var a = t[i + 1], b = t[i + 2];
        if (a && a.k === 'close') { put(tk.raw + a.raw); i++; continue; }
        if (a && a.k === 'text' && a.raw.indexOf('\n') < 0 && b && b.k === 'close') { put(tk.raw + a.raw + b.raw); i += 2; continue; }
        put(tk.raw);
        depth++;
      } else if (tk.k === 'close') { depth--; put(tk.raw); }
      else if (tk.k === 'text') put(tk.raw.trim());
      else put(tk.raw);
    }
    return { out: out.join('\n') };
  }

  function minify(text) {
    var r = tokenize(text);
    if (r.error) return r;
    return { out: r.toks.map(function (t) { return t.raw; }).join('') };
  }

  return { format: format, minify: minify };
})();
