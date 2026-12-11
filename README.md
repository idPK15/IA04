# Coordination et concentration des forces : simulation multi-agent d'un combat tactique

## Descriptif

Deux équipes de X unités s'affrontent sur une carte 2D en grille comportant des obstacles qui bloquent les déplacements et les tirs. Chaque équipe compte X soldats (rapides, portée moyenne), Y tanks (lent, résistant, dégâts élevés) et Z camions (sans arme, ravitaille en munitions les alliés proches).

Chaque unité est un agent autonome exécuté dans sa propre **goroutine** : à chaque tick, elle reçoit sa perception locale (ennemis et alliés visibles, obstacles, messages), choisit une action (se déplacer, tirer, ravitailler, attendre) et l'envoie par **channel** à un contrôleur central. Celui-ci attend toutes les actions, résout les conflits dans un ordre déterministe et met à jour le monde, ce qui garantit des simulations reproductibles.

Les équipes suivent des stratégies de coordination croissante : **S0** individualiste (chacun vise l'ennemi le plus proche), **S1** partage des positions ennemies, **S2** concentration des tirs sur une cible commune, **S3** cohésion du groupe autour du tank. Deux stratégies s'y ajoutent : **S4** tir réparti (comme S2, mais l'armée planifie tous ses tirs du tour : les ennemis les plus faibles d'abord, juste assez de tirs pour les tuer, aucun tir gaspillé sur une cible déjà condamnée) et **S5** garder la distance (comme S2, mais une unité qui ne peut pas tirer n'entre pas dans la portée d'un ennemi qu'elle surclasse en portée, ex. un sniper face à de l'infanterie).

Le backend est écrit en Go. Un client léger web ou lourd (ebiten) affiche la carte et le combat en temps réel (démarrer, pause, réinitialiser) ; un mode sans affichage enchaîne les simulations pour les expériences.

**Cadre théorique** : les lois de Lanchester (1916). Pour des combats en duels, la force d'une armée est proportionnelle à son effectif (loi linéaire) ; si les tirs se concentrent, elle l'est au carré de son effectif (loi carrée). La simulation permet de voir quelles règles individuelles font émerger l'une ou l'autre.

## Question

**À effectifs égaux, dans quelle mesure la coordination entre agents autonomes améliore-t-elle l'issue d'un combat, et jusqu'à quel désavantage numérique peut-elle compenser l'infériorité ?**

## Indicateurs clés

|Indicateur|Ce qu'il mesure|
|---|---|
|**Taux de victoire** (± intervalle de confiance, ≥ 200 runs par configuration)|Efficacité globale de chaque stratégie, en confrontation S0 à S3|
|**Survivants et PV restants** du vainqueur|Ampleur de la victoire, comparée aux prédictions de Lanchester|
|**Seuil de compensation** : effectif minimal (7 contre 6, 7 contre 5…) auquel l'équipe coordonnée gagne encore ≥ 50 %|Réponse directe à la seconde partie de la question|
|**Exposant de concentration p**, ajusté sur les courbes d'effectifs : dA/dt = −β·Bᵖ|0 ≈ duels (loi linéaire), 1 ≈ tirs concentrés (loi carrée)|
|**Tirs gaspillés** (sur une cible déjà condamnée) et **munitions consommées**|Coût de la coordination et rôle du ravitaillement|
|**Durée du combat**|Rapidité de la décision selon la stratégie|

## Lancer une partie

```
go run ./cmd/main --seed 42 --size 10 --obstacles 30 --symmetry vertical --strategies S0,S3
```

- `--seed` : graine de la partie (0 ou absent = aléatoire). Elle est toujours affichée : la relancer rejoue exactement la même partie.
- `--size` : la carte fait size × size cases, 8 minimum (défaut 10).
- `--obstacles` : pourcentage de cases obstacles, de 0 à 40 (défaut 30).
- `--symmetry` : `vertical` ou `horizontal` → 2 armées ; `double` → carte en 4 quarts identiques, de 2 à 4 armées (défaut `vertical`).
- `--strategies` : une stratégie par armée, parmi S0, S1, S2, S3, S4, S5 (défaut `S2,S2`). Ex. avec 4 armées : `--symmetry double --strategies S0,S1,S2,S3`.
- `--headless` : joue sans affichage et n'affiche que le résultat.
- `--games` : nombre de parties avec `--headless` (défaut 1), jouées en parallèle avec les graines seed, seed+1… Le résumé indique les victoires par armée, les nuls par élimination simultanée ou par limite de tours et la durée moyenne. Exemple `--headless --games 200 --strategies S0,S3`.
- `--compositions` : les unités de chaque armée, une composition par armée ou une seule pour toutes (défaut `balanced`). Soit un preset, soit une lettre par unité : `T` (tank), `I` (infanterie), `S` (sniper), ex. `TIIS`. La première unité est le général.

### Compositions d'armée

Les presets coûtent tous 7 points (coût indicatif : tank 3, sniper 2, infanterie 1), pour comparer des armées « à coût égal » :

|Preset|Unités|Idée|
|---|---|---|
|`balanced`|T I I S|une unité de chaque type + 1 infanterie (composition par défaut)|
|`tanks`|T T I|peu d'unités, très résistantes|
|`snipers`|I S S S|longue portée, fragiles|
|`infantry`|I I I I I I I|beaucoup d'unités faibles (loi carrée de Lanchester)|

Ex. : `--headless --games 200 --strategies S2,S2 --compositions snipers,tanks`, ou une armée sur mesure : `--compositions TTSS,balanced`.

Tous les flags sont optionnels (`go run ./cmd/main --help` pour la liste).

### Paramètres de partie

Tous les paramètres d'une partie (carte, stratégies, composition de chaque armée, nombre maximal de tours) sont dans `cmd/config`, avec leurs valeurs par défaut (`config.Default()`). Les flags ne font que modifier cette config.

## Le Relais d’Atlas — 2186

Sur une station isolée, les expéditions Aurore et Éclipse se disputent l’accès au dernier relais de communication.

```powershell
go run ./cmd/guiapp
```

Aurore (ambre, cercle) correspond à l’armée 1 de la console, Éclipse (bleu, losange) à l’armée 2. Les rovers lourds (**T**), robots de terrain (**I**) et sentinelles optiques (**S**) correspondent aux tanks, à l’infanterie et aux snipers du moteur. La première unité de chaque composition est le général.

Dans chaque colonne, choisissez un preset ou **Personnalisée** pour saisir une suite de lettres comme `TTSS`, puis choisissez S0 à S5. Saisissez une graine ou laissez le champ vide pour un tirage au lancement. La carte utilise les paramètres par défaut du moteur (10 × 10, 30 % d’obstacles, symétrie verticale, 200 tours au maximum).

En jeu, **Espace** met en pause ou reprend, **N** avance d’un tour, **↑** et **↓** règlent la vitesse, **R** relance à l’identique. À la fin, **Rejouer à l’identique** conserve tous les paramètres et la graine affichée, **Nouvelle graine** change la graine et **Modifier les armées** rouvre la sélection avec les choix précédents.

### Démonstrations PowerShell

**A. Stratégies.** Choisissez `balanced` des deux côtés, S0 pour Aurore, S1 pour Éclipse et la graine `2`. S0 décide avec les observations de chaque unité. S1 utilise aussi les informations partagées par son armée. Les deux camps s’éliminent au tour 13.

```powershell
go run ./cmd/main --headless --seed 2 --size 10 --obstacles 30 --symmetry vertical --strategies 'S0,S1' --compositions 'balanced,balanced'
```

**B. Compositions.** Choisissez `tanks` pour Aurore, `snipers` pour Éclipse, S2 des deux côtés et la graine `1`. Éclipse gagne au tour 13 avec deux survivants. Dans les deux exemples, cliquez sur **Lancer**, puis **Rejouer à l’identique** si vous souhaitez revoir la même partie.

```powershell
go run ./cmd/main --headless --seed 1 --size 10 --obstacles 30 --symmetry vertical --strategies 'S2,S2' --compositions 'tanks,snipers'
```

### Vérifications headless

Mesures de vérification de l’intégration sur trois séries de 60 parties, avec les graines 1 à 60 et la carte par défaut. Chaque ligne totalise 60 parties.

```powershell
go run ./cmd/main --headless --seed 1 --games 60 --strategies 'S0,S1' --compositions 'balanced,balanced'
go run ./cmd/main --headless --seed 1 --games 60 --strategies 'S2,S2' --compositions 'tanks,snipers'
go run ./cmd/main --headless --seed 1 --games 60 --strategies 'S4,S5' --compositions 'TTSS,snipers'
```

|Compositions Aurore / Éclipse|Stratégies|Victoires Aurore|Victoires Éclipse|Nuls simultanés|Nuls à la limite|
|---|---|---:|---:|---:|---:|
|`balanced` / `balanced`|S0 / S1|11|10|37|2|
|`tanks` / `snipers`|S2 / S2|8|51|1|0|
|`TTSS` / `snipers`|S4 / S5|41|13|5|1|
