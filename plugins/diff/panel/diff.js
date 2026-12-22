// diff.js: diferença por linha (Myers, O((N+M)·D)) e saída unificada
var GlzDiff = (function () {
  'use strict';

  // linhas com a marca de quebra no fim (a última pode não ter)
  function split(t) {
    if (t === '') return [];
    var l = t.split('\n'), eol = t[t.length - 1] === '\n';
    if (eol) l.pop();
    return l.map(function (s, i) { return { s: s, eol: eol || i < l.length - 1 }; });
  }
  function key(x) { return x.s + (x.eol ? '\n' : ''); }

  // ops {t: ' '|'-'|'+', s, eol}; mais de max linhas mudadas: {error}
  function lines(a, b, max) {
    max = max || 2000;
    var A = split(a), B = split(b), ka = A.map(key), kb = B.map(key);
    var pre = 0, suf = 0;
    while (pre < A.length && pre < B.length && ka[pre] === kb[pre]) pre++;
    while (suf < A.length - pre && suf < B.length - pre && ka[A.length - 1 - suf] === kb[B.length - 1 - suf]) suf++;
    var a1 = ka.slice(pre, A.length - suf), b1 = kb.slice(pre, B.length - suf), N = a1.length, M = b1.length;
    var off = Math.min(N + M, max) + 1, V = new Int32Array(2 * off + 1), trace = [], D = -1;
    for (var d = 0; d <= N + M; d++) {
      if (d > max) return { error: 'diferença grande demais (mais de ' + max + ' linhas mudaram)' };
      trace.push(V.slice(off - d - 1, off + d + 2));
      for (var k = -d; k <= d; k += 2) {
        var x = k === -d || (k !== d && V[off + k - 1] < V[off + k + 1]) ? V[off + k + 1] : V[off + k - 1] + 1, y = x - k;
        while (x < N && y < M && a1[x] === b1[y]) { x++; y++; }
        V[off + k] = x;
        if (x >= N && y >= M) { D = d; break; }
      }
      if (D >= 0) break;
    }
    // caminho de volta
    var mid = [], cx = N, cy = M;
    for (d = D; d > 0; d--) {
      var T = trace[d], base = d + 1, kk = cx - cy;
      var down = kk === -d || (kk !== d && T[base + kk - 1] < T[base + kk + 1]);
      var pk = down ? kk + 1 : kk - 1, px = T[base + pk], py = px - pk;
      while (cx > px && cy > py) { mid.push({ t: ' ', i: --cx }); cy--; }
      if (down) mid.push({ t: '+', j: --cy }); else mid.push({ t: '-', i: --cx });
    }
    while (cx > 0) { mid.push({ t: ' ', i: --cx }); cy--; }
    mid.reverse();
    var out = [];
    function put(t, x) { out.push({ t: t, s: x.s, eol: x.eol }); }
    for (var i = 0; i < pre; i++) put(' ', A[i]);
    mid.forEach(function (o) { put(o.t, o.t === '+' ? B[pre + o.j] : A[pre + o.i]); });
    for (i = A.length - suf; i < A.length; i++) put(' ', A[i]);
    return out;
  }

  // formato unificado do diff -u, com ctx linhas de contexto
  function unified(ops, ctx) {
    ctx = ctx === undefined ? 3 : ctx;
    var out = '--- a\n+++ b\n', ia = [], ib = [], na = 0, nb = 0;
    ops.forEach(function (o) { ia.push(na); ib.push(nb); if (o.t !== '+') na++; if (o.t !== '-') nb++; });
    var changes = [];
    ops.forEach(function (o, i) { if (o.t !== ' ') changes.push(i); });
    var h = 0;
    while (h < changes.length) {
      var start = Math.max(0, changes[h] - ctx), end = changes[h];
      while (h + 1 < changes.length && changes[h + 1] - end <= 2 * ctx + 1) end = changes[++h];
      end = Math.min(ops.length - 1, end + ctx);
      h++;
      var la = 0, lb = 0, body = '';
      for (var i = start; i <= end; i++) {
        var o = ops[i];
        if (o.t !== '+') la++;
        if (o.t !== '-') lb++;
        body += o.t + o.s + '\n' + (o.eol ? '' : '\\ No newline at end of file\n');
      }
      out += '@@ -' + (la ? ia[start] + 1 : ia[start]) + ',' + la + ' +' + (lb ? ib[start] + 1 : ib[start]) + ',' + lb + ' @@\n' + body;
    }
    return out;
  }

  return { lines: lines, unified: unified };
})();
