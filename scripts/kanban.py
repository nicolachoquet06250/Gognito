#!/usr/bin/env python3
"""Suivi de la planification : kanban et ordre d'implémentation.

Usage :
    python3 scripts/kanban.py                  # régénère KANBAN.md et ORDRE-IMPLEMENTATION.md
    python3 scripts/kanban.py demarrer <id>    # - [ ] -> - [~]
    python3 scripts/kanban.py terminer <id>    # - [ ] / - [~] -> - [x]
    python3 scripts/kanban.py rouvrir  <id>    # - [~] / - [x] -> - [ ]

<id> est un ID de tâche, ex. P1-L1-F01-T1.
Option --root <chemin> : racine du projet (défaut : parent de scripts/).
"""
import argparse
import pathlib
import re
import sys

PRIO_ORDER = {"Critique": 0, "Haute": 1, "Moyenne": 2, "Basse": 3}
TASK_RE = re.compile(r"^- \[(?P<mark>[ ~x])\] (?P<id>P\d+-L\d+-F\d+-T\d+) \((?P<prio>[^)]+)\) — (?P<title>.*)$")
TITLE_RE = re.compile(r"^# (?P<id>P\d+-L\d+-F\d+) — (?P<title>.*)$")
PRIO_RE = re.compile(r"^- \*\*Priorité\*\* : (?P<prio>.+)$")
RANK_RE = re.compile(r"^- \*\*Rang global d'implémentation\*\* : n°(?P<rank>\d+)/(?P<total>\d+)$")


def load_features(plan_dir):
    features = []
    for path in sorted(plan_dir.glob("phase-*/lot-*/F*.md")):
        text = path.read_text(encoding="utf-8")
        if "- **Statut** : Retirée" in text:
            continue  # fonctionnalité retirée : ni tâche ni fonctionnalité au kanban
        feat = {"path": path, "rel": path.relative_to(plan_dir), "tasks": []}
        for line in text.splitlines():
            if m := TITLE_RE.match(line):
                feat["id"], feat["title"] = m.group("id"), m.group("title")
            elif m := PRIO_RE.match(line):
                feat["prio"] = m.group("prio").strip()
            elif m := RANK_RE.match(line):
                feat["rank"] = int(m.group("rank"))
            elif m := TASK_RE.match(line):
                feat["tasks"].append({"id": m.group("id"), "mark": m.group("mark"),
                                       "prio": m.group("prio"), "title": m.group("title")})
        if "id" not in feat or not feat["tasks"]:
            raise SystemExit(f"fichier de fonctionnalité illisible : {path}")
        phase, lot, fnum = re.match(r"P(\d+)-L(\d+)-F(\d+)", feat["id"]).groups()
        feat["phase"], feat["lot"], feat["fnum"] = int(phase), int(lot), int(fnum)
        marks = [t["mark"] for t in feat["tasks"]]
        feat["status"] = "Terminé" if all(m == "x" for m in marks) else \
            "En cours" if any(m in "~x" for m in marks) else "À faire"
        features.append(feat)
    return features


def ordered(features):
    return sorted(features, key=lambda f: (f["phase"], PRIO_ORDER[f["prio"]], f["lot"], f["fnum"]))


def counters(features):
    tasks = [t for f in features for t in f["tasks"]]
    return {
        "features": len(features),
        "features_done": sum(1 for f in features if f["status"] == "Terminé"),
        "tasks": len(tasks),
        "tasks_done": sum(1 for t in tasks if t["mark"] == "x"),
        "tasks_doing": sum(1 for t in tasks if t["mark"] == "~"),
    }


def card(feat):
    title = feat["title"].replace("[", "(").replace("]", ")")
    return f"    {feat['id']}[{feat['id']} · {feat['prio']} · {title} · {len(feat['tasks'])} tâches]"


def write_kanban(plan_dir, features):
    total = counters(features)
    lines = ["# Kanban — clone de Cognito en Go", "",
             f"**Global : {total['tasks_done']}/{total['tasks']} tâches terminées · "
             f"{total['tasks_doing']} en cours · "
             f"{total['features_done']}/{total['features']} fonctionnalités terminées**", "",
             "Généré par `scripts/kanban.py` depuis les fichiers de fonctionnalités — ne pas éditer à la main.", ""]
    for phase in sorted({f["phase"] for f in features}):
        pf = ordered([f for f in features if f["phase"] == phase])
        c = counters(pf)
        known = {0: "Cadrage et fondations", 1: "MVP drop-in", 2: "Administration complète",
                 3: "Fidélité étendue", 4: "Extensions"}
        phase_title = known.get(phase, pf[0]["path"].parent.parent.name)
        lines += [f"## Phase {phase} — {phase_title}", "",
                  f"{c['tasks_done']}/{c['tasks']} tâches terminées · {c['tasks_doing']} en cours · "
                  f"{c['features_done']}/{c['features']} fonctionnalités terminées", "",
                  "```mermaid", "kanban"]
        for col_id, col_title in [("todo", "À faire"), ("doing", "En cours"), ("done", "Terminé")]:
            lines.append(f"  {col_id}[{col_title}]")
            lines += [card(f) for f in pf if f["status"] == col_title]
        lines += ["```", ""]
    for heading, mark in [("En cours", "~"), ("Terminé", "x")]:
        lines += [f"## Tâches — {heading}", ""]
        items = [(f, t) for f in ordered(features) for t in f["tasks"] if t["mark"] == mark]
        if items:
            lines += [f"- [{t['id']}]({f['rel'].as_posix()}) ({t['prio']}) — {t['title']}" for f, t in items]
        else:
            lines.append("_Aucune._")
        lines.append("")
    (plan_dir / "KANBAN.md").write_text("\n".join(lines), encoding="utf-8")


def write_order(plan_dir, features):
    lines = ["# Ordre d'implémentation — clone de Cognito en Go", "",
             "Ordre implicite : **phase, puis priorité, puis lot, puis numéro de fonctionnalité**.",
             "Généré par `scripts/kanban.py` — ne pas éditer à la main.", "",
             "| Rang | Fonctionnalité | Priorité | Phase / Lot | Tâches | Statut |",
             "|---|---|---|---|---|---|"]
    for i, f in enumerate(ordered(features), 1):
        done = sum(1 for t in f["tasks"] if t["mark"] == "x")
        lines.append(f"| {i} | [{f['id']} — {f['title']}]({f['rel'].as_posix()}) | {f['prio']} "
                      f"| P{f['phase']} / L{f['lot']} | {done}/{len(f['tasks'])} | {f['status']} |")
    (plan_dir / "ORDRE-IMPLEMENTATION.md").write_text("\n".join(lines) + "\n", encoding="utf-8")


def set_task_mark(plan_dir, task_id, new_mark):
    for path in sorted(plan_dir.glob("phase-*/lot-*/F*.md")):
        text = path.read_text(encoding="utf-8")
        if "- **Statut** : Retirée" in text:
            continue  # fonctionnalité retirée : ni tâche ni fonctionnalité au kanban
        pattern = re.compile(r"^- \[[ ~x]\] " + re.escape(task_id) + r" ", re.M)
        if pattern.search(text):
            path.write_text(pattern.sub(f"- [{new_mark}] {task_id} ", text, count=1), encoding="utf-8")
            return path
    raise SystemExit(f"tâche introuvable : {task_id}")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", nargs="?", choices=["demarrer", "terminer", "rouvrir"])
    parser.add_argument("task_id", nargs="?")
    parser.add_argument("--root", default=str(pathlib.Path(__file__).resolve().parent.parent),
                        help="racine du projet (défaut : parent de scripts/)")
    args = parser.parse_args(argv)
    plan_dir = pathlib.Path(args.root) / "planification"
    if not plan_dir.is_dir():
        raise SystemExit(f"planification introuvable : {plan_dir}")
    if args.command:
        if not args.task_id:
            parser.error(f"{args.command} exige un ID de tâche, ex. P1-L1-F01-T1")
        mark = {"demarrer": "~", "terminer": "x", "rouvrir": " "}[args.command]
        path = set_task_mark(plan_dir, args.task_id, mark)
        print(f"{args.task_id} -> [{mark}] dans {path.relative_to(pathlib.Path(args.root))}")
    features = load_features(plan_dir)
    write_kanban(plan_dir, features)
    write_order(plan_dir, features)
    c = counters(features)
    print(f"kanban régénéré : {c['tasks_done']}/{c['tasks']} tâches terminées, "
          f"{c['tasks_doing']} en cours, {c['features']} fonctionnalités")
    return 0


if __name__ == "__main__":
    sys.exit(main())
