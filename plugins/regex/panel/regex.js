// regex.js: casamentos de uma expressão regular (sintaxe do JavaScript)
var GlzRegex = (function () {
  'use strict';

  // "/a+/gi" colado vira source "a+" com as flags dele (menos g, que é
  // sempre ligado aqui) e literal: true; um caminho como /usr/bin/x (barra
  // solta no miolo) ou flags que não existem ficam como a própria expressão
  function parse(src, flags) {
    var m = /^\/(.*)\/([a-z]*)$/s.exec(src);
    if (m && m[1] && !/(^|[^\\])(\\\\)*\//.test(m[1]) && /^(?!.*(.).*\1)[dgimsuvy]*$/.test(m[2])) {
      return { source: m[1], flags: m[2].replace(/g/g, ''), literal: true };
    }
    return { source: src, flags: flags.replace(/g/g, '') };
  }

  // até opts.limit casamentos (1000) e opts.budget ms (300) entre um e
  // outro; um casamento só que demora (backtracking) não tem como parar
  function run(src, flags, text, opts) {
    opts = opts || {};
    var limit = opts.limit || 1000, budget = opts.budget === undefined ? 300 : opts.budget, p = parse(src, flags), re;
    try { re = new RegExp(p.source, p.flags + 'g'); } catch (e) { return { error: 'expressão inválida: ' + e.message }; }
    var out = [], truncated = false, start = Date.now(), m;
    // nome de cada grupo pela posição (o RegExp não diz qual índice é qual nome)
    var probe = new RegExp('|' + p.source, p.flags).exec(''), nameAt = [];
    if (probe && probe.groups) Object.keys(probe.groups).forEach(function (k) { nameAt[idx(p.source, k)] = k; });
    while ((m = re.exec(text)) !== null) {
      if (out.length >= limit || Date.now() - start > budget) { truncated = true; break; }
      var groups = [];
      for (var i = 1; i < m.length; i++) groups.push({ name: nameAt[i - 1] || null, value: m[i] });
      out.push({ index: m.index, end: m.index + m[0].length, text: m[0], groups: groups });
      if (m[0] === '') {
        var cp = text.codePointAt(re.lastIndex);
        re.lastIndex += p.flags.indexOf('u') >= 0 || p.flags.indexOf('v') >= 0 ? (cp > 0xffff ? 2 : 1) : 1;
        if (re.lastIndex > text.length) break;
      }
    }
    return { matches: out, truncated: truncated };
  }

  // índice (0 = primeiro grupo) do grupo nomeado k na expressão: conta os
  // parênteses que abrem grupo de captura antes de (?<k>
  function idx(src, k) {
    var n = 0, inClass = false;
    for (var i = 0; i < src.length; i++) {
      var c = src[i];
      if (c === '\\') { i++; continue; }
      if (inClass) { if (c === ']') inClass = false; continue; }
      if (c === '[') { inClass = true; continue; }
      if (c !== '(') continue;
      if (src[i + 1] !== '?') { n++; continue; }
      if (src[i + 2] === '<' && src[i + 3] !== '=' && src[i + 3] !== '!') {
        if (src.substr(i + 3, k.length + 1) === k + '>') return n;
        n++;
      }
    }
    return -1;
  }

  // quantificador ilimitado (+, *, {n,}) na posição i?
  function unbounded(src, i) { return src[i] === '+' || src[i] === '*' || /^\{\d+,\}/.test(src.slice(i)); }

  // grupo com quantificador ilimitado dentro e outro em cima, como (a+)+:
  // o motor pode levar minutos (backtracking) e trava o terminal junto
  function risky(src) {
    var stack = [{ inner: false }];
    for (var i = 0; i < src.length; i++) {
      var c = src[i];
      if (c === '\\') { i++; if (unbounded(src, i + 1)) stack[stack.length - 1].inner = true; continue; }
      if (c === '[') {
        for (i++; i < src.length && src[i] !== ']'; i++) if (src[i] === '\\') i++;
        if (unbounded(src, i + 1)) stack[stack.length - 1].inner = true;
        continue;
      }
      if (c === '(') { stack.push({ inner: false }); continue; }
      if (c === ')' && stack.length > 1) {
        var g = stack.pop(), q = unbounded(src, i + 1);
        if (g.inner && q) return true;
        if (g.inner || q) stack[stack.length - 1].inner = true;
        continue;
      }
      if (unbounded(src, i + 1) && c !== '+' && c !== '*' && c !== '?' && c !== '|' && c !== '(') stack[stack.length - 1].inner = true;
    }
    return false;
  }

  return { parse: parse, run: run, risky: risky };
})();
