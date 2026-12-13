#!/usr/bin/env bash
# Roda a matriz do spike: {gtk4,gtk3} × {canvas,xterm-dom,xterm-webgl} × {ws,eval}
# × {latency,flood,idle}, mais a referência do Ghostty no flood.
# Uso: ./bench.sh [saida.jsonl]   (abre janelas na tela; não mexa no mouse/teclado)
set -u
cd "$(dirname "$0")"
OUT=${1:-results.jsonl}
DATA=${DATA:-$(mktemp -d)}
FILE=$DATA/flood100.txt
PROBES=${PROBES:-300}

go build -o spike . || exit 1

if [ ! -s "$FILE" ]; then
  echo "gerando $FILE (100 MB, com cores e UTF-8)…"
  python3 - "$FILE" <<'EOF'
import sys
w = open(sys.argv[1], 'w'); n = 0; i = 0
while n < 100 * 1024 * 1024:
    s = '\x1b[3%dm%07d\x1b[0m lorem ipsum dolor sit amet, consectetur adipiscing elit — ação número %d\n' % (i % 8, i, i * 7)
    w.write(s); n += len(s.encode()); i += 1
EOF
fi

run() {
  echo ">> $*"
  timeout 180 ./spike -out "$OUT" -file "$FILE" -probes "$PROBES" "$@" 2>&1 \
    | grep -E "resultado|panic|fatal" | sed 's/^.*resultado: /   /' | cut -c1-200
}

for gtk in "" "-gtk3"; do
  for mode in canvas xterm-dom xterm-webgl; do
    for tr in ws eval; do
      for b in latency flood idle; do
        run -bench "$b" -mode "$mode" -transport "$tr" $gtk
      done
    done
  done
done

# Referência: Ghostty (nativo, GPU) no mesmo arquivo. Mede só o tempo do cat.
if command -v ghostty >/dev/null; then
  for i in 1 2 3; do
    T=$DATA/ghostty_ms
    rm -f "$T"
    timeout 120 ghostty -e bash -c "s=\$(date +%s%N); cat '$FILE'; e=\$(date +%s%N); echo \$(( (e-s)/1000000 )) > '$T'" >/dev/null 2>&1
    if [ -s "$T" ]; then
      printf '{"bench":"flood","mode":"ghostty","transport":"-","gtk":"-","drain_ms":%s}\n' "$(cat "$T")" >> "$OUT"
      echo ">> ghostty flood: $(cat "$T") ms"
    fi
  done
fi

python3 report.py "$OUT"
