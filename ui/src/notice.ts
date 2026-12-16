// Aviso no canto da janela (erros e avisos da config). Texto vazio esconde.
let box: HTMLDivElement | null = null;
let timer = 0;

/** há um aviso na tela */
export function noticeShown(): boolean { return box !== null; }

export function showNotice(text: string): void {
  clearTimeout(timer);
  if (!text) { box?.remove(); box = null; return; }
  if (!box) {
    box = document.createElement('div');
    box.className = 'notice';
    box.title = 'Clique para fechar';
    box.addEventListener('mousedown', (e) => { e.preventDefault(); showNotice(''); });
    document.body.appendChild(box);
  }
  box.textContent = text;
  timer = window.setTimeout(() => showNotice(''), 8000);
}
