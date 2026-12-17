#!/usr/bin/env python3
"""Vérifie les liens relatifs Markdown de docs/ et planification/."""
import pathlib, re, sys

racine = pathlib.Path(__file__).resolve().parent.parent
lien = re.compile(r"\[[^\]]*\]\(([^)]+)\)")
cassés = []
for md in list((racine / "docs").rglob("*.md")) + list((racine / "planification").rglob("*.md")):
    for cible in lien.findall(md.read_text(encoding="utf-8")):
        cible = cible.split("#")[0].strip()
        if not cible or "://" in cible or cible.startswith("mailto:"):
            continue
        if not (md.parent / cible).exists():
            cassés.append(f"{md.relative_to(racine)} -> {cible}")
if cassés:
    print("Liens cassés :"); print("\n".join(cassés)); sys.exit(1)
print("Liens internes OK")
