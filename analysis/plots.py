"""Graphiques des résultats headless (fichiers CSV écrits avec --csv).

Usage, depuis la racine du projet :

    python analysis/plots.py                 # lit les CSV du dossier courant
    python analysis/plots.py --dir chemin --out analysis/figures

Il crée dans --out (par défaut analysis/figures, ignoré par git) :

- matrix_<nom>.png pour chaque resultats_matrix_<nom>.csv (écrit avec
  --matrix) : carte de chaleur du pourcentage de victoires de l'armée 1
  (ligne) parmi les parties décisives, avec le nombre de nuls dans chaque case.
  La diagonale (une stratégie contre elle-même) est grisée : sur une carte
  symétrique, les deux armées y jouent en miroir et presque tout est nul ;
- effectif.png à partir des resultats_nombre*.csv (une série par fichier,
  armée 1 contre armée 2) : pourcentage de victoires de l'armée 1 parmi les
  parties décisives selon le rapport des effectifs, avec un intervalle de
  confiance à 95 % (Wilson), une courbe par stratégie de l'armée 1 et par
  taille de carte.

Les valeurs tracées sont aussi écrites dans --out (matrix_<nom>_valeurs.csv,
effectif_valeurs.csv), pour les vérifier.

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
    decisive = pd.DataFrame(0, index=names, columns=names)
    values = []
    for (s1, s2), cell in games.groupby(["s1", "s2"]):
        w1 = int((cell["winner"] == 1).sum())
        w2 = int((cell["winner"] == 2).sum())
        draws.loc[s1, s2] = int((cell["winner"] == 0).sum())
        decisive.loc[s1, s2] = w1 + w2
        if w1 + w2 > 0:
            percent.loc[s1, s2] = 100 * w1 / (w1 + w2)
        values.append({"strategy1": s1, "strategy2": s2, "wins1": w1, "wins2": w2,
                       "draws": draws.loc[s1, s2], "percent1": percent.loc[s1, s2]})

    # The diagonal is a strategy against itself: on a symmetric map both armies
    # play mirrored games, nearly all drawn, so its percentage rests on a
    # handful of games. It is greyed out instead of coloured.
    colours = percent.to_numpy(dtype=float).copy()
    for i in range(len(names)):
        colours[i, i] = float("nan")

    fig, ax = plt.subplots(figsize=(7, 6))
    ax.set_facecolor("#d9d9d9")  # shows through the NaN of the diagonal
    image = ax.imshow(colours, cmap="RdBu", vmin=0, vmax=100)
    ax.set_xticks(range(len(names)), names)
    ax.set_yticks(range(len(names)), names)
    ax.set_xlabel("Stratégie de l'armée 2")
    ax.set_ylabel("Stratégie de l'armée 1")
    for i, s1 in enumerate(names):
        for j, s2 in enumerate(names):
            if i == j:
                text = f"miroir\n{decisive.loc[s1, s2]} décisives\n{draws.loc[s1, s2]} nuls"
            else:
                value = percent.loc[s1, s2]
                text = ("-" if pd.isna(value) else f"{value:.0f} %") + f"\n{draws.loc[s1, s2]} nuls"
            ax.text(j, i, text, ha="center", va="center", fontsize=8)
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
    pd.DataFrame(values).to_csv(out_dir / f"matrix_{name}_valeurs.csv", index=False)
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

    table.to_csv(out_dir / "effectif_valeurs.csv", index=False)

    # One panel per map size, so that the curves of different maps don't
    # cover each other.
    sizes = sorted(table["size"].unique())
    fig, axes = plt.subplots(1, len(sizes), figsize=(6 * len(sizes), 5.5), sharey=True, squeeze=False)
    colours = {"S0": "tab:blue", "S4": "tab:red"}
    for ax, size in zip(axes[0], sizes):
        for strategy, group in table[table["size"] == size].groupby("strategy"):
            # Two series can have the same ratio (6 c. 7 and 12 c. 14): move
            # them a little apart, one label on the left, the other on the right.
            group = group.copy()
            rank = group.groupby("ratio").cumcount()
            count = group.groupby("ratio")["ratio"].transform("size")
            group["x"] = group["ratio"] + (rank - (count - 1) / 2) * 0.012
            ax.errorbar(group["x"], group["p"],
                        yerr=[group["p"] - group["low"], group["high"] - group["p"]],
                        marker="o", capsize=3, color=colours.get(strategy),
                        label=f"armée 1 en {strategy}")
            dy = 6 if strategy == "S4" else -12  # S0 is low: label it underneath
            for (_, r), k, n in zip(group.iterrows(), rank, count):
                left = n > 1 and k == 0
                ax.annotate(f"{r['a']} c. {r['b']}", (r["x"], r["p"]), textcoords="offset points",
                            xytext=(-5 if left else 5, dy), ha="right" if left else "left", fontsize=7)
        ax.axhline(50, color="grey", linestyle="--", linewidth=1)
        ax.set_xlabel("Effectif de l'armée 1 / effectif de l'armée 2")
        ax.set_title(f"Carte {size} × {size}")
        ax.set_ylim(-4, 102)
        ax.legend(fontsize=8, loc="upper left")
    axes[0][0].set_ylabel("% de victoires de l'armée 1 parmi les parties décisives")
    fig.suptitle("Victoires selon l'effectif (infanterie seule, armée 2 toujours en S0), IC 95 % de Wilson")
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
