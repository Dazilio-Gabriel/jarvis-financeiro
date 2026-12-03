"""Gera os PNG do app instalavel (PWA) a partir do frontend/public/favicon.svg.

Uso:  python scripts/gerar-icones.py
Precisa do Microsoft Edge (renderiza o SVG) e do Pillow (pip install pillow).
Rodar de novo so quando o favicon.svg mudar; os PNG gerados ficam versionados.
"""

import re
import subprocess
import sys
import tempfile
from pathlib import Path

from PIL import Image

RAIZ = Path(__file__).resolve().parent.parent
PUBLICO = RAIZ / "frontend" / "public"
EDGE = [
    Path(r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"),
    Path(r"C:\Program Files\Microsoft\Edge\Application\msedge.exe"),
]
LADO = 1024  # renderiza grande e reduz: borda mais limpa que renderizar direto em 192


def desenho_mascaravel(svg: str) -> str:
    """Icone "maskable": o Android recorta em circulo ou quadrado arredondado, entao o fundo
    vai ate a borda (sem cantos redondos) e o desenho fica nos 70% centrais."""
    sem_cantos = re.sub(r' rx="16"', "", svg)
    partes = re.match(r"(.*?</defs>)(<rect[^>]*/><rect[^>]*/>)(.*)(</svg>)", sem_cantos, re.S)
    if not partes:
        sys.exit("favicon.svg mudou de estrutura: ajuste desenho_mascaravel()")
    cabeca, fundo, desenho, fim = partes.groups()
    return f'{cabeca}{fundo}<g transform="translate(32 32) scale(.7) translate(-32 -32)">{desenho}</g>{fim}'


def renderizar(svg: str, destino: Path, pasta: Path) -> Image.Image:
    edge = next((e for e in EDGE if e.exists()), None)
    if edge is None:
        sys.exit("Microsoft Edge nao encontrado")
    svg = re.sub(r'width="64" height="64"', f'width="{LADO}" height="{LADO}"', svg, count=1)
    pagina = pasta / (destino.stem + ".html")
    pagina.write_text(
        f'<!doctype html><html><body style="margin:0;overflow:hidden;background:transparent">{svg}</body></html>',
        encoding="utf-8",
    )
    bruto = pasta / (destino.stem + ".png")
    subprocess.run(
        [str(edge), "--headless", "--disable-gpu", "--hide-scrollbars", "--default-background-color=00000000",
         f"--window-size={LADO},{LADO}", f"--screenshot={bruto}", pagina.as_uri()],
        check=True, capture_output=True, timeout=120,
    )
    return Image.open(bruto).convert("RGBA").crop((0, 0, LADO, LADO))


def main() -> None:
    svg = (PUBLICO / "favicon.svg").read_text(encoding="utf-8")
    with tempfile.TemporaryDirectory() as tmp:
        pasta = Path(tmp)
        normal = renderizar(svg, PUBLICO / "icone", pasta)
        cheio = renderizar(desenho_mascaravel(svg), PUBLICO / "icone-cheio", pasta)

        saidas = {
            "icone-192.png": normal.resize((192, 192), Image.LANCZOS),
            "icone-512.png": normal.resize((512, 512), Image.LANCZOS),
            "icone-mascara-512.png": cheio.resize((512, 512), Image.LANCZOS).convert("RGB"),
            # o iPhone nao aceita transparencia no icone da tela inicial: usa o de fundo cheio
            "apple-touch-icon.png": cheio.resize((180, 180), Image.LANCZOS).convert("RGB"),
        }
        for nome, imagem in saidas.items():
            imagem.save(PUBLICO / nome, optimize=True)
            print(f"{nome}: {imagem.size[0]}x{imagem.size[1]}, {(PUBLICO / nome).stat().st_size} bytes")


if __name__ == "__main__":
    main()
