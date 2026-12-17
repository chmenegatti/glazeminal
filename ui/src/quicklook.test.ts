// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest';
import { formatSize, QuickLookOverlay } from './quicklook';

afterEach(() => { document.body.innerHTML = ''; });

describe('formatSize', () => {
  it('pt-BR curto', () => {
    expect(formatSize(120)).toBe('120 B');
    expect(formatSize(850 * 1024)).toBe('850 KB');
    expect(formatSize(2.3 * 1024 * 1024)).toBe('2,3 MB');
    expect(formatSize(1.2 * 1024 ** 3)).toBe('1,2 GB');
  });
});

const msg = { id: 'v1', index: 1, items: [{ name: 'a.png', size: 10 }, { name: 'b.png', size: 2_411_725 }, { name: 'c.png', size: 5 }] };
const k = (key: string) => new KeyboardEvent('keydown', { key });
const src = () => document.querySelector('.quicklook img')!.getAttribute('src');

describe('QuickLookOverlay', () => {
  it('mostra a imagem atual e o rodapé', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    expect(src()).toBe('media/v1/1');
    expect(document.body.textContent).toContain('b.png');
    expect(document.body.textContent).toContain('2,3 MB');
    expect(document.body.textContent).toContain('2 de 3');
    o.destroy();
  });

  it('setas e Home/End andam sem dar a volta', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    o.key(k('ArrowRight')); expect(src()).toBe('media/v1/2');
    o.key(k('ArrowRight')); expect(src()).toBe('media/v1/2');
    o.key(k('Home')); expect(src()).toBe('media/v1/0');
    o.key(k('ArrowLeft')); expect(src()).toBe('media/v1/0');
    o.key(k('End')); expect(src()).toBe('media/v1/2');
    expect(document.body.textContent).toContain('3 de 3');
    o.destroy();
  });

  it('Espaço alterna tamanho real e trocar de imagem volta a ajustar', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    const box = document.querySelector('.quicklook')!;
    o.key(k(' ')); expect(box.classList.contains('actual')).toBe(true);
    o.key(k(' ')); expect(box.classList.contains('actual')).toBe(false);
    o.key(k(' ')); o.key(k('ArrowRight')); expect(box.classList.contains('actual')).toBe(false);
    o.destroy();
  });

  it('O abre no visualizador e fecha; Esc fecha; destroy avisa o Go', () => {
    const sent: object[] = []; let closed = 0;
    const o = new QuickLookOverlay(msg, (m) => sent.push(m), () => closed++);
    expect(o.key(k('o'))).toBe(true);
    expect(sent).toContainEqual({ t: 'quicklook-open', text: 'v1', n: 1 });
    expect(closed).toBe(1);
    o.key(k('Escape')); expect(closed).toBe(2);
    expect(o.key(k('x'))).toBe(true); // nada vai ao terminal
    o.destroy();
    expect(sent).toContainEqual({ t: 'quicklook-close', text: 'v1' });
    expect(document.querySelector('.quicklook')).toBeNull();
  });

  it('clique fora fecha', () => {
    let closed = 0;
    const o = new QuickLookOverlay(msg, () => {}, () => closed++);
    document.querySelector('.quicklook')!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    expect(closed).toBe(1);
    o.destroy();
  });

  it('erro de carga mostra a mensagem', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    document.querySelector('.quicklook img')!.dispatchEvent(new Event('error'));
    expect(document.body.textContent).toContain('Não foi possível mostrar esta imagem.');
    expect(document.body.textContent).toContain('O abre no visualizador do sistema');
    o.key(k('ArrowRight'));
    expect(document.body.textContent).not.toContain('Não foi possível mostrar esta imagem.');
    o.destroy();
  });

  it('carga mostra as dimensões', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    const img = document.querySelector('.quicklook img')!;
    Object.defineProperty(img, 'naturalWidth', { value: 1920 });
    Object.defineProperty(img, 'naturalHeight', { value: 1080 });
    img.dispatchEvent(new Event('load'));
    expect(document.body.textContent).toContain('1920×1080');
    o.destroy();
  });

  it('clique na imagem ou no rodapé não tira o foco do terminal nem fecha', () => {
    let closed = 0;
    const o = new QuickLookOverlay(msg, () => {}, () => closed++);
    for (const sel of ['.quicklook img', '.ql-bar']) {
      const ev = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
      document.querySelector(sel)!.dispatchEvent(ev);
      expect(ev.defaultPrevented).toBe(true);
    }
    expect(closed).toBe(0);
    o.destroy();
  });
});
