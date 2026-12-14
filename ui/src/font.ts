// Pilha de fontes padrão (configurável na Fase 2). O canvas do WebKitGTK
// não usa fallback do sistema para a área de uso privado (U+E000–U+F8FF),
// onde ficam os ícones de Nerd Font/powerline de prompts como o do zsh,
// então fontes Nerd conhecidas entram na pilha antes da genérica.
export const DEFAULT_FONT_FAMILY = [
  '"JetBrains Mono"',
  '"JetBrainsMono Nerd Font Mono"',
  '"MesloLGS Nerd Font Mono"',
  '"FiraCode Nerd Font Mono"',
  '"Hack Nerd Font Mono"',
  '"Symbols Nerd Font Mono"',
  '"DejaVu Sans Mono"',
  'monospace',
].join(', ');
