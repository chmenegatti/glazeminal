// url.js: codifica e decodifica URL e mostra as partes de uma URL
var GlzUrl = (function () {
  'use strict';

  // mode 'enc' | 'dec'; whole: codifica a URL inteira (mantém : / ? & =)
  function run(text, mode, whole) {
    try {
      if (mode === 'enc') return { out: whole ? encodeURI(text) : encodeURIComponent(text) };
      return { out: decodeURIComponent(text.replace(/\+/g, ' ')) };
    } catch (e) {
      return { error: mode === 'enc' ? 'texto com caractere solto (surrogate)' : 'sequência % inválida' };
    }
  }

  function dec(s) { try { return decodeURIComponent(s); } catch (e) { return s; } }

  // partes de uma URL absoluta; null se não for uma
  function parts(text) {
    var t = text.trim(), u;
    if (!/^[a-z][a-z0-9+.\-]*:/i.test(t)) return null;
    try { u = new URL(t); } catch (e) { return null; }
    var out = [{ label: 'Esquema', value: u.protocol.replace(/:$/, '') }];
    if (u.username) out.push({ label: 'Usuário', value: dec(u.username) });
    if (u.password) out.push({ label: 'Senha', value: '••••' });
    if (u.hostname) out.push({ label: 'Host', value: u.hostname });
    if (u.port) out.push({ label: 'Porta', value: u.port });
    if (u.pathname) out.push({ label: 'Caminho', value: dec(u.pathname) });
    u.searchParams.forEach(function (v, k) { out.push({ label: '?' + k, value: v }); });
    if (u.hash) out.push({ label: 'Fragmento', value: dec(u.hash.slice(1)) });
    return out;
  }

  function looks(text) { return /%[0-9A-Fa-f]{2}/.test(text); }

  return { run: run, parts: parts, looks: looks };
})();
