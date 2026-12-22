// cidr.js: rede, máscara, broadcast, hosts de um endereço IPv4 ou IPv6
// (contas em BigInt)
var GlzCidr = (function () {
  'use strict';

  function fail(msg) { throw { cidr: msg }; }

  function parse4(s) {
    var p = s.split('.');
    if (p.length !== 4) fail('IPv4 inválido');
    var n = 0n;
    p.forEach(function (x) {
      if (/^0\d/.test(x)) fail('IPv4 inválido (zero à esquerda)');
      if (!/^\d{1,3}$/.test(x) || +x > 255) fail('IPv4 inválido');
      n = n * 256n + BigInt(+x);
    });
    return n;
  }

  function parse6(s) {
    // IPv4 no fim (::ffff:1.2.3.4) vira os dois últimos grupos
    var v4 = /^(.*:)(\d+\.\d+\.\d+\.\d+)$/.exec(s);
    if (v4) {
      var n4 = parse4(v4[2]);
      s = v4[1] + (n4 >> 16n).toString(16) + ':' + (n4 & 0xffffn).toString(16);
    }
    var halves = s.split('::');
    if (halves.length > 2) fail('IPv6 inválido');
    function groups(h) { return h === '' ? [] : h.split(':'); }
    var a = groups(halves[0]), b = halves.length === 2 ? groups(halves[1]) : [];
    var fill = 8 - a.length - b.length;
    if (halves.length === 2 ? fill < 1 : fill !== 0) fail('IPv6 inválido');
    var all = a.concat(new Array(fill).fill('0'), b), n = 0n;
    all.forEach(function (g) {
      if (!/^[0-9a-f]{1,4}$/i.test(g)) fail('IPv6 inválido');
      n = (n << 16n) | BigInt(parseInt(g, 16));
    });
    return n;
  }

  function str4(n) {
    return [24n, 16n, 8n, 0n].map(function (k) { return String((n >> k) & 255n); }).join('.');
  }

  // RFC 5952: minúsculas, sem zeros à esquerda, a maior sequência de 2+
  // grupos zero vira :: (a primeira, no empate)
  function str6(n) {
    if (n >> 32n === 0xffffn) return '::ffff:' + str4(n & 0xffffffffn);
    var g = [];
    for (var i = 7; i >= 0; i--) g.push(((n >> BigInt(i * 16)) & 0xffffn).toString(16));
    var best = -1, len = 0;
    for (var j = 0; j < 8;) {
      if (g[j] !== '0') { j++; continue; }
      var k = j;
      while (k < 8 && g[k] === '0') k++;
      if (k - j > len && k - j >= 2) { best = j; len = k - j; }
      j = k;
    }
    if (best < 0) return g.join(':');
    return g.slice(0, best).join(':') + '::' + g.slice(best + len).join(':');
  }

  function thousands(n) { return n.toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.'); }

  function within(n, net, p, bits) { return (n >> BigInt(bits - p)) === (net >> BigInt(bits - p)); }

  var T4 = [['10.0.0.0', 8, 'privado (RFC 1918)'], ['172.16.0.0', 12, 'privado (RFC 1918)'], ['192.168.0.0', 16, 'privado (RFC 1918)'],
    ['127.0.0.0', 8, 'loopback'], ['169.254.0.0', 16, 'link-local'], ['100.64.0.0', 10, 'CGNAT (RFC 6598)'],
    ['192.0.2.0', 24, 'documentação'], ['198.51.100.0', 24, 'documentação'], ['203.0.113.0', 24, 'documentação'],
    ['255.255.255.255', 32, 'broadcast'], ['224.0.0.0', 4, 'multicast'], ['240.0.0.0', 4, 'reservado'], ['0.0.0.0', 8, 'esta rede']];
  var T6 = [['::1', 128, 'loopback'], ['::', 128, 'não especificado'], ['::ffff:0:0', 96, 'IPv4 mapeado'],
    ['fe80::', 10, 'link-local'], ['fc00::', 7, 'ULA (privado)'], ['ff00::', 8, 'multicast'],
    ['2001:db8::', 32, 'documentação'], ['2000::', 3, 'global']];

  // o tipo da rede inteira: a faixa especial que a contém; se ela só
  // contém faixas especiais, misto
  function kind(t, parse, net, p, bits, dflt) {
    if (p === 0) return 'todo o espaço de endereços';
    for (var i = 0; i < t.length; i++) if (t[i][1] <= p && within(net, parse(t[i][0]), t[i][1], bits)) return t[i][2];
    for (i = 0; i < t.length; i++) if (t[i][1] > p && within(parse(t[i][0]), net, p, bits)) return 'misto (inclui faixas especiais)';
    return dflt;
  }

  // "a.b.c.d/p", "a.b.c.d/m.m.m.m", "a.b.c.d" (/32), "x::y/p", "x::y" (/128)
  function info(s) {
    try {
      s = s.trim();
      var slash = s.split('/');
      if (slash.length > 2) fail('use endereço/prefixo');
      var v6 = slash[0].indexOf(':') >= 0, bits = v6 ? 128 : 32, zone = '';
      // zona do IPv6 (fe80::1%eth0, da saída do ip addr)
      if (v6 && slash[0].indexOf('%') > 0) { zone = slash[0].slice(slash[0].indexOf('%') + 1); slash[0] = slash[0].slice(0, slash[0].indexOf('%')); }
      var addr = v6 ? parse6(slash[0]) : parse4(slash[0]), p = bits;
      if (slash.length === 2) {
        if (!v6 && slash[1].indexOf('.') >= 0) {
          var m = parse4(slash[1]), inv = (~m) & 0xffffffffn;
          if ((inv & (inv + 1n)) !== 0n) fail('máscara não contígua');
          p = 32 - inv.toString(2).replace(/^0+/, '').length;
        } else {
          if (!/^\d+$/.test(slash[1]) || +slash[1] > bits) fail('prefixo fora de 0–' + bits);
          p = +slash[1];
        }
      }
      var host = BigInt(bits - p), size = 1n << host, all = (1n << BigInt(bits)) - 1n;
      var mask = all ^ (size - 1n), net = addr & mask, last = net | (size - 1n), str = v6 ? str6 : str4, rows = [];
      if (addr !== net) rows.push({ label: 'Endereço', value: str(addr) });
      rows.push({ label: 'Rede', value: str(net) + '/' + p });
      if (zone) rows.push({ label: 'Zona', value: zone });
      if (v6) {
        rows.push({ label: 'Primeiro', value: str(net) });
        rows.push({ label: 'Último', value: str(last) });
        rows.push({ label: 'Endereços', value: host > 32n ? '2^' + host + ' (' + thousands(size) + ')' : thousands(size) });
        rows.push({ label: 'Tipo', value: kind(T6, parse6, net, p, 128, 'reservado') });
      } else {
        var first = p >= 31 ? net : net + 1n, end = p >= 31 ? last : last - 1n;
        rows.push({ label: 'Máscara', value: str4(mask) });
        rows.push({ label: 'Wildcard', value: str4(size - 1n) });
        rows.push({ label: 'Broadcast', value: p >= 31 ? '—' : str4(last) });
        rows.push({ label: 'Primeiro host', value: str4(first) });
        rows.push({ label: 'Último host', value: str4(end) });
        rows.push({ label: 'Hosts', value: thousands(p >= 31 ? size : size - 2n) });
        rows.push({ label: 'Endereços', value: thousands(size) });
        rows.push({ label: 'Tipo', value: kind(T4, parse4, net, p, 32, 'público') });
      }
      return { rows: rows, cidr: str(net) + '/' + p };
    } catch (e) {
      if (e && e.cidr) return { error: e.cidr };
      throw e;
    }
  }

  return { info: info };
})();
