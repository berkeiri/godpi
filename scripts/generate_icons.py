#!/usr/bin/env python3
import os
import subprocess
from PIL import Image

def generate_icons():
    src_png = "build/appicon.png"
    if not os.path.exists(src_png):
        print(f"Error: {src_png} not found")
        return

    img = Image.open(src_png).convert("RGBA")
    os.makedirs("build/darwin", exist_ok=True)
    os.makedirs("build/windows", exist_ok=True)

    # 1. Generate Windows icon.ico (multi-resolution: 16, 24, 32, 48, 64, 128, 256)
    ico_sizes = [(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)]
    ico_imgs = [img.resize(s, Image.Resampling.LANCZOS) for s in ico_sizes]
    ico_imgs[0].save("build/windows/icon.ico", format="ICO", sizes=ico_sizes, append_images=ico_imgs[1:])
    print("[+] Generated build/windows/icon.ico")

    # 2. Generate macOS icon.icns using iconutil
    iconset_dir = "build/darwin/AppIcon.iconset"
    os.makedirs(iconset_dir, exist_ok=True)

    icns_sizes = [
        (16, "icon_16x16.png"),
        (32, "icon_16x16@2x.png"),
        (32, "icon_32x32.png"),
        (64, "icon_32x32@2x.png"),
        (128, "icon_128x128.png"),
        (256, "icon_128x128@2x.png"),
        (256, "icon_256x256.png"),
        (512, "icon_256x256@2x.png"),
        (512, "icon_512x512.png"),
        (1024, "icon_512x512@2x.png"),
    ]

    for size, filename in icns_sizes:
        resized = img.resize((size, size), Image.Resampling.LANCZOS)
        resized.save(os.path.join(iconset_dir, filename))

    subprocess.run(["iconutil", "-c", "icns", iconset_dir, "-o", "build/darwin/icon.icns"], check=True)
    subprocess.run(["rm", "-rf", iconset_dir])
    print("[+] Generated build/darwin/icon.icns")

if __name__ == "__main__":
    generate_icons()
