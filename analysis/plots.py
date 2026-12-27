"""Graphiques des résultats headless (fichiers CSV écrits avec --csv).

Usage, depuis la racine du projet :

    python analysis/plots.py                 # lit les CSV du dossier courant
    python analysis/plots.py --dir chemin --out analysis/figures

Il crée dans --out (par défaut analysis/figures, ignoré par git) :

- matrix_<nom>.png pour chaque resultats_matrix_<nom>.csv (écrit avec
  --matrix) : carte de chaleur du pourcentage de victoires de l'armée 1
  (ligne) parmi les parties décisives, avec le nombre de nuls dans chaque case ;
- effectif.png à partir des resultats_nombre*.csv (une série par fichier,
  armée 1 contre armée 2) : pourcentage de victoires de l'armée 1 parmi les
  parties décisives selon le rapport des effectifs, avec un intervalle de
  confiance à 95 % (Wilson), une courbe par stratégie de l'armée 1 et par
  taille de carte.

Les effectifs, stratégies et tailles sont lus dans les colonnes du CSV
(compo1, compo2, strategy1, size), pas dans les noms de fichiers.

Dépendances : pandas et matplotlib.
"""

import argparse
import math
from pathlib import Path

import matplotlib

matplotlib.use("Agg")  # écrit des fichiers, sans fenêtre
import matplotlib.pyplot as plt  # noqa: E402
import pandas as pd  # noqa: E402


def wilson(wins, n, z=1.96):
    """Proportion wins/n et son intervalle de confiance de Wilson à 95 %."""
    if n == 0:
        return float("nan"), float("nan"), float("nan")
    p = wins / n
    d = 1 + z * z / n
    centre = (p + z * z / (2 * n)) / d
    half = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return p, centre - half, centre + half


def short(strategy):
    """S4FireAllocation -> S4."""
    return strategy[:2]


def matrix_heatmap(csv_path, out_dir):
    games = pd.read_csv(csv_path)
    games["s1"] = games["strategy1"].map(short)
    games["s2"] = games["strategy2"].map(short)
    names = sorted(set(games["s1"]) | set(games["s2"]))

    percent = pd.DataFrame(float("nan"), index=names, columns=names)
    draws = pd.DataFrame(0, index=names, columns=names)
    for (s1, s2), cell in games.groupby(["s1", "s2"]):
        w1 = int((cell["winner"] == 1).sum())
        w2 = int((cell["winner"] == 2).sum())
        draws.loc[s1, s2] = int((cell["winner"] == 0).sum())
        if w1 + w2 > 0:
            percent.loc[s1, s2] = 100 * w1 / (w1 + w2)

    fig, ax = plt.subplots(figsize=(7, 6))
    image = ax.imshow(percent.to_numpy(dtype=float), cmap="RdBu", vmin=0, vmax=100)
    ax.set_xticks(range(len(names)), names)
    ax.set_yticks(range(len(names)), names)
    ax.set_xlabel("Stratégie de l'armée 2")
    ax.set_ylabel("Stratégie de l'armée 1")
    for i, s1 in enumerate(names):
        for j, s2 in enumerate(names):
            value = percent.loc[s1, s2]
            text = "-" if pd.isna(value) else f"{value:.0f} %"
            ax.text(j, i, f"{text}\n{draws.loc[s1, s2]} nuls", ha="center", va="center", fontsize=8)
    first = games.iloc[0]
    per_cell = len(games) // max(1, len(names) ** 2)
    ax.set_title(
        f"Victoires de l'armée 1 parmi les parties décisives\n"
        f"{per_cell} parties par case, carte {first['size']}, composition {first['compo1']}"
    )
    fig.colorbar(image, ax=ax, label="% de victoires de l'armée 1")
    fig.tight_layout()
    name = csv_path.stem.removeprefix("resultats_matrix_")
    out = out_dir / f"matrix_{name}.png"
    fig.savefig(out, dpi=120)
    plt.close(fig)
    return out


def numbers_curve(csv_paths, out_dir):
    rows = []
    for path in csv_paths:
        games = pd.read_csv(path)
        first = games.iloc[0]
        a, b = len(first["compo1"]), len(first["compo2"])
        w1 = int((games["winner"] == 1).sum())
        w2 = int((games["winner"] == 2).sum())
        p, low, high = wilson(w1, w1 + w2)
        rows.append({
            "strategy": short(first["strategy1"]), "size": int(first["size"]),
            "a": a, "b": b, "ratio": a / b, "p": 100 * p, "low": 100 * low, "high": 100 * high,
        })
    table = pd.DataFrame(rows).sort_values(["strategy", "size", "ratio"])

    fig, ax = plt.subplots(figsize=(8, 5))
    for (strategy, size), group in table.groupby(["strategy", "size"]):
        ax.errorbar(group["ratio"], group["p"],
                    yerr=[group["p"] - group["low"], group["high"] - group["p"]],
                    marker="o", capsize=3, label=f"armée 1 en {strategy}, carte {size}")
        for _, r in group.iterrows():
            ax.annotate(f"{r['a']} c. {r['b']}", (r["ratio"], r["p"]),
                        textcoords="offset points", xytext=(4, 4), fontsize=7)
    ax.axhline(50, color="grey", linestyle="--", linewidth=1)
    ax.set_xlabel("Effectif de l'armée 1 / effectif de l'armée 2 (armée 2 toujours en S0)")
    ax.set_ylabel("% de victoires de l'armée 1 parmi les parties décisives")
    ax.set_ylim(-2, 102)
    ax.set_title("Victoires selon l'effectif (infanterie seule), IC 95 % de Wilson")
    ax.legend(fontsize=8)
    fig.tight_layout()
    out = out_dir / "effectif.png"
    fig.savefig(out, dpi=120)
    plt.close(fig)
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--dir", default=".", help="dossier des resultats_*.csv")
    parser.add_argument("--out", default="analysis/figures", help="dossier des images")
    args = parser.parse_args()
    data, out_dir = Path(args.dir), Path(args.out)
    out_dir.mkdir(parents=True, exist_ok=True)

    matrices = sorted(data.glob("resultats_matrix_*.csv"))
    numbers = sorted(data.glob("resultats_nombre*.csv"))
    for path in matrices:
        print("écrit", matrix_heatmap(path, out_dir))
    if numbers:
        print("écrit", numbers_curve(numbers, out_dir))
    if not matrices and not numbers:
        print(f"aucun resultats_matrix_*.csv ni resultats_nombre*.csv dans {data}")


if __name__ == "__main__":
    main()
