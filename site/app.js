// Versão e links de download vêm da última release do GitHub; sem rede, a
// página fica com o link para a lista de releases.
(async () => {
  try {
    const r = await fetch('https://api.github.com/repos/chmenegatti/glazeminal/releases/latest');
    if (!r.ok) return;
    const rel = await r.json();
    const v = rel.tag_name.replace(/^v/, '');
    document.querySelectorAll('.v').forEach((e) => { e.textContent = v; });
    document.getElementById('versao').textContent = `Versão ${v} · Linux x86_64`;
    const deb = rel.assets.find((a) => a.name.endsWith('_amd64.deb'));
    const b = document.getElementById('baixar');
    if (deb && /ubuntu|debian|mint|pop/i.test(navigator.userAgent)) {
      b.href = deb.browser_download_url;
      b.textContent = `Baixar o .deb ${v}`;
    } else {
      b.href = rel.html_url;
    }
  } catch { /* fica o link padrão */ }
})();
