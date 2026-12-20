"""Genera build/appicon.png y build/windows/icon.ico para MobagPDM."""

from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
BUILD = ROOT / "build"
BG = (20, 27, 36, 255)
BORDER = (61, 79, 102, 255)
ACCENT = (138, 180, 248, 255)
CURSOR = (232, 120, 50, 255)
FONT_PATH = Path(r"C:\Windows\Fonts\segoeuib.ttf")


def render(size: int) -> Image.Image:
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    pad = max(2, size // 14)
    radius = max(4, size // 5)
    bw = max(1, size // 96)
    d.rounded_rectangle(
        (pad, pad, size - pad - 1, size - pad - 1),
        radius=radius,
        fill=BG,
        outline=BORDER,
        width=bw,
    )
    if size >= 48:
        dot = max(2, size // 32)
        gap = dot + max(1, dot // 2)
        y = pad + gap
        x0 = pad + gap
        for i, color in enumerate(
            [(248, 81, 73, 255), (232, 120, 50, 255), (63, 185, 80, 255)]
        ):
            cx = x0 + i * gap
            d.ellipse((cx, y, cx + dot, y + dot), fill=color)
    font_size = max(10, int(size * 0.5))
    try:
        font = ImageFont.truetype(str(FONT_PATH), font_size)
    except OSError:
        font = ImageFont.load_default()
    text = "M"
    bbox = d.textbbox((0, 0), text, font=font)
    tw, th = bbox[2] - bbox[0], bbox[3] - bbox[1]
    x = (size - tw) // 2 - bbox[0]
    y = (size - th) // 2 - bbox[1] + size // 40
    d.text((x, y), text, font=font, fill=ACCENT)
    if size >= 32:
        cw = max(4, size // 6)
        ch = max(2, size // 18)
        cx = (size - cw) // 2
        cy = min(size - pad - ch - 1, y + th + max(2, size // 28))
        d.rounded_rectangle((cx, cy, cx + cw, cy + ch), radius=ch // 2, fill=CURSOR)
    return img


def main() -> None:
    master = render(1024)
    BUILD.mkdir(parents=True, exist_ok=True)
    master.save(BUILD / "appicon.png", optimize=True)

    sizes = [256, 128, 64, 48, 32, 16]
    images = [master.resize((s, s), Image.Resampling.LANCZOS) for s in sizes]
    ico_path = BUILD / "windows" / "icon.ico"
    ico_path.parent.mkdir(parents=True, exist_ok=True)
    images[0].save(
        ico_path,
        format="ICO",
        sizes=[(s, s) for s in sizes],
        append_images=images[1:],
    )

    public = ROOT / "frontend" / "public"
    public.mkdir(exist_ok=True)
    images[4].save(public / "favicon.ico", format="ICO", sizes=[(32, 32)])
    images[4].save(public / "favicon-32.png", format="PNG")

    icon256 = master.resize((256, 256), Image.Resampling.LANCZOS)
    icon16 = master.resize((16, 16), Image.Resampling.LANCZOS)
    winres_targets = [ROOT / "winres", *(ROOT / "cmd" / sub / "winres" for sub in ("mobagpdm-cli", "mobagpdm-mcp"))]
    for winres in winres_targets:
        winres.mkdir(parents=True, exist_ok=True)
        icon256.save(winres / "icon.png", optimize=True)
        icon16.save(winres / "icon16.png", optimize=True)

    _run_go_winres(ROOT)
    for sub in ("mobagpdm-cli", "mobagpdm-mcp"):
        _run_go_winres(ROOT / "cmd" / sub)

    print(f"Generado: {BUILD / 'appicon.png'}")
    print(f"Generado: {ico_path}")


def _run_go_winres(cwd: Path) -> None:
    import shutil
    import subprocess

    exe = shutil.which("go-winres")
    if not exe:
        import os

        go_bin = Path(os.environ.get("GOPATH", Path.home() / "go")) / "bin" / "go-winres.exe"
        if go_bin.is_file():
            exe = str(go_bin)
    if not exe:
        print(f"(omitido go-winres en {cwd}: no está instalado)")
        return
    subprocess.run([exe, "make", "--arch", "amd64"], cwd=cwd, check=True)


if __name__ == "__main__":
    main()