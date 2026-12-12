# vxtest vs go test

Run: https://github.com/versatile-labs/acceptance/actions/runs/48872646958
Repositories planned: 25, repetitions: 3

| scenario | repos | wins | ties | losses | median wall ratio | median CPU ratio | median memory ratio | parity failures |
|---|---|---|---|---|---|---|---|---|
| full-cold | 25 | 1 | 12 | 12 | 1.04 | 1.08 | 1.10 | 4 |
| pr-cold | 25 | 4 | 11 | 10 | 1.01 | 1.01 | 1.05 | 3 |
| pr-warm | 25 | 7 | 8 | 10 | 1.02 | 1.02 | 1.05 | 4 |
| rerun | 25 | 18 | 0 | 7 | 0.36 | 0.14 | 0.37 | 1 |

Ratio = vxtest median wall / go test median wall (below 1 is faster). win < 0.95, loss > 1.05, tie otherwise.

## full-cold

| repo | go test wall s | vxtest wall s | ratio | go CPU s | vxtest CPU s | go mem MB | vxtest mem MB | parity | reps |
|---|---|---|---|---|---|---|---|---|---|
| TheAlgorithms/Go | 53.8 | 73.7 | 1.37 | 103.3 | 164.6 | 563 | 847 | ok | 3/3 |
| beego/beego | 131.2 | 128.2 | 0.98 | 204.8 | 321.7 | 2558 | 3120 | ok | 3/3 |
| caddyserver/caddy | 98.0 | 143.6 | 1.46 | 360.7 | 535.8 | 4368 | 4937 | ok | 3/3 |
| charmbracelet/bubbletea | 15.6 | 15.9 | 1.02 | 46.5 | 46.6 | 509 | 557 | ok | 3/3 |
| cli/cli | 123.3 | 176.2 | 1.43 | 456.0 | 685.1 | 2441 | 5846 | ok | 3/3 |
| derailed/k9s | 197.8 | 227.8 | 1.15 | 740.1 | 870.4 | 8238 | 9703 | ok | 3/3 |
| evanw/esbuild | 23.6 | 23.4 | 0.99 | 83.8 | 83.5 | 894 | 924 | ok | 3/3 |
| fatedier/frp | 57.2 | 95.0 | 1.66 | 212.5 | 369.5 | 1309 | 1870 | DIFF | 3/3 |
| gin-gonic/gin | 38.9 | 39.3 | 1.01 | 141.0 | 141.3 | 1909 | 1904 | ok | 3/3 |
| gitleaks/gitleaks | 22.0 | 22.0 | 1.00 | 79.1 | 78.9 | 911 | 965 | ok | 3/3 |
| go-playground/validator | 20.7 | 21.8 | 1.05 | 73.4 | 75.2 | 799 | 833 | ok | 3/3 |
| gofiber/fiber | 109.6 | 125.9 | 1.15 | 305.1 | 405.8 | 1608 | 2172 | ok | 3/3 |
| gohugoio/hugo | 1153.2 | 1245.4 | 1.08 | 4522.0 | 4901.1 | 14891 | 14939 | ok | 3/3 |
| helm/helm | 201.1 | 265.4 | 1.32 | 686.1 | 949.3 | 5145 | 6623 | DIFF | 3/3 |
| jesseduffield/lazygit | 52.6 | 52.8 | 1.00 | 197.4 | 198.6 | 1679 | 1738 | ok | 3/3 |
| junegunn/fzf | 20.7 | 18.8 | 0.90 | 58.4 | 56.5 | 617 | 637 | ok | 3/3 |
| labstack/echo | 17.2 | 16.8 | 0.97 | 55.6 | 56.2 | 820 | 840 | ok | 3/3 |
| nektos/act | 59.3 | 60.8 | 1.02 | 148.7 | 151.8 | 1355 | 1443 | ok | 3/3 |
| restic/restic | 84.2 | 87.5 | 1.04 | 298.9 | 322.7 | 2413 | 2697 | ok | 3/3 |
| robertkrimen/otto | 18.1 | 18.4 | 1.01 | 63.7 | 60.7 | 765 | 761 | ok | 3/3 |
| spf13/cobra | 14.9 | 15.0 | 1.01 | 49.4 | 49.3 | 493 | 543 | ok | 3/3 |
| spf13/viper | 20.0 | 20.8 | 1.04 | 73.6 | 75.8 | 671 | 697 | ok | 3/3 |
| syncthing/syncthing | 132.7 | 153.4 | 1.16 | 309.0 | 432.2 | 2080 | 2699 | DIFF | 3/3 |
| wagoodman/dive | 59.5 | 89.3 | 1.50 | 217.7 | 341.8 | 1647 | 1955 | ok | 3/3 |
| zeromicro/go-zero | 134.8 | 220.9 | 1.64 | 470.3 | 790.8 | 3927 | 5749 | DIFF | 3/3 |

## pr-cold

| repo | go test wall s | vxtest wall s | ratio | go CPU s | vxtest CPU s | go mem MB | vxtest mem MB | parity | reps |
|---|---|---|---|---|---|---|---|---|---|
| TheAlgorithms/Go | 56.7 | 6.9 | 0.12 | 116.7 | 22.4 | 533 | 524 | ok | 3/3 |
| beego/beego | 119.5 | 20.5 | 0.17 | 198.2 | 73.2 | 2562 | 969 | ok | 3/3 |
| caddyserver/caddy | 96.0 | 94.4 | 0.98 | 353.1 | 356.4 | 4376 | 5125 | ok | 3/3 |
| charmbracelet/bubbletea | 15.6 | 15.8 | 1.01 | 46.6 | 47.0 | 494 | 532 | ok | 3/3 |
| cli/cli | 122.5 | 175.0 | 1.43 | 454.0 | 680.4 | 2447 | 5732 | ok | 3/3 |
| derailed/k9s | 190.7 | 224.8 | 1.18 | 729.2 | 872.0 | 8322 | 9853 | ok | 3/3 |
| evanw/esbuild | 22.8 | 23.0 | 1.01 | 82.9 | 83.8 | 913 | 935 | ok | 3/3 |
| fatedier/frp | 56.7 | 90.5 | 1.60 | 210.8 | 352.5 | 1310 | 1891 | ok | 3/3 |
| gin-gonic/gin | 39.0 | 37.7 | 0.97 | 141.0 | 132.6 | 1874 | 1858 | ok | 3/3 |
| gitleaks/gitleaks | 20.7 | 20.4 | 0.98 | 76.0 | 73.6 | 913 | 939 | ok | 3/3 |
| go-playground/validator | 20.6 | 20.8 | 1.01 | 73.8 | 73.9 | 792 | 833 | ok | 3/3 |
| gofiber/fiber | 110.7 | 127.8 | 1.15 | 320.2 | 396.9 | 1578 | 2173 | ok | 3/3 |
| gohugoio/hugo | 1163.7 | 1260.3 | 1.08 | 4568.6 | 4956.3 | 15122 | 15111 | ok | 3/3 |
| helm/helm | 199.8 | 270.4 | 1.35 | 687.0 | 968.2 | 5179 | 6620 | DIFF | 3/3 |
| jesseduffield/lazygit | 52.8 | 50.0 | 0.95 | 197.2 | 189.7 | 1741 | 1713 | ok | 3/3 |
| junegunn/fzf | 20.6 | 18.7 | 0.91 | 58.8 | 56.1 | 606 | 644 | ok | 3/3 |
| labstack/echo | 17.1 | 16.6 | 0.97 | 56.4 | 56.0 | 809 | 833 | ok | 3/3 |
| nektos/act | 59.0 | 65.2 | 1.10 | 148.1 | 156.8 | 1380 | 1423 | ok | 3/3 |
| restic/restic | 84.8 | 92.9 | 1.10 | 304.4 | 339.1 | 2424 | 2675 | ok | 3/3 |
| robertkrimen/otto | 18.1 | 17.5 | 0.96 | 64.0 | 57.8 | 765 | 741 | ok | 3/3 |
| spf13/cobra | 14.8 | 15.5 | 1.04 | 49.0 | 50.3 | 524 | 533 | ok | 3/3 |
| spf13/viper | 20.0 | 20.5 | 1.03 | 73.1 | 73.7 | 690 | 690 | ok | 3/3 |
| syncthing/syncthing | 130.7 | 152.4 | 1.17 | 309.5 | 427.6 | 2126 | 2711 | DIFF | 3/3 |
| wagoodman/dive | 58.8 | 59.0 | 1.00 | 214.8 | 217.9 | 1642 | 1921 | ok | 3/3 |
| zeromicro/go-zero | 135.6 | 211.1 | 1.56 | 469.4 | 790.0 | 3896 | 5766 | DIFF | 3/3 |

## pr-warm

| repo | go test wall s | vxtest wall s | ratio | go CPU s | vxtest CPU s | go mem MB | vxtest mem MB | parity | reps |
|---|---|---|---|---|---|---|---|---|---|
| TheAlgorithms/Go | 0.8 | 0.8 | 0.93 | 1.5 | 1.0 | 263 | 234 | DIFF | 3/3 |
| beego/beego | 18.8 | 3.8 | 0.20 | 12.2 | 10.3 | 687 | 699 | DIFF | 3/3 |
| caddyserver/caddy | 35.4 | 34.1 | 0.97 | 119.3 | 127.3 | 3251 | 2855 | ok | 3/3 |
| charmbracelet/bubbletea | 4.6 | 4.8 | 1.04 | 5.5 | 5.6 | 238 | 259 | ok | 3/3 |
| cli/cli | 7.3 | 6.6 | 0.90 | 19.4 | 18.0 | 1272 | 1439 | ok | 3/3 |
| derailed/k9s | 12.9 | 30.3 | 2.34 | 31.8 | 87.2 | 4810 | 6224 | ok | 3/3 |
| evanw/esbuild | 10.0 | 10.2 | 1.02 | 35.0 | 36.0 | 658 | 751 | ok | 3/3 |
| fatedier/frp | 6.4 | 5.8 | 0.90 | 14.0 | 11.4 | 720 | 653 | ok | 3/3 |
| gin-gonic/gin | 3.1 | 3.2 | 1.04 | 6.7 | 6.9 | 627 | 645 | ok | 3/3 |
| gitleaks/gitleaks | 1.9 | 2.2 | 1.15 | 4.1 | 3.9 | 525 | 551 | ok | 3/3 |
| go-playground/validator | 6.6 | 6.7 | 1.02 | 23.4 | 23.8 | 605 | 643 | ok | 3/3 |
| gofiber/fiber | 75.2 | 73.8 | 0.98 | 187.8 | 203.5 | 1625 | 1700 | ok | 3/3 |
| gohugoio/hugo | 1019.3 | 1087.4 | 1.07 | 3994.7 | 4286.7 | 15159 | 15172 | ok | 3/3 |
| helm/helm | 47.9 | 52.0 | 1.09 | 145.7 | 167.0 | 3094 | 4330 | DIFF | 3/3 |
| jesseduffield/lazygit | 25.5 | 25.3 | 0.99 | 97.0 | 97.6 | 1555 | 1538 | ok | 3/3 |
| junegunn/fzf | 7.6 | 5.1 | 0.66 | 12.4 | 9.7 | 453 | 481 | ok | 3/3 |
| labstack/echo | 4.5 | 4.1 | 0.91 | 10.5 | 10.6 | 606 | 625 | ok | 3/3 |
| nektos/act | 30.4 | 34.0 | 1.12 | 34.2 | 42.6 | 844 | 1000 | ok | 3/3 |
| restic/restic | 18.1 | 21.4 | 1.18 | 40.2 | 50.3 | 1512 | 1589 | ok | 3/3 |
| robertkrimen/otto | 3.1 | 3.1 | 1.00 | 7.1 | 6.4 | 440 | 444 | ok | 3/3 |
| spf13/cobra | 2.3 | 2.7 | 1.17 | 5.0 | 5.5 | 321 | 347 | ok | 3/3 |
| spf13/viper | 1.4 | 1.6 | 1.10 | 4.0 | 4.3 | 411 | 441 | ok | 3/3 |
| syncthing/syncthing | 40.3 | 43.2 | 1.07 | 30.9 | 49.1 | 997 | 1213 | DIFF | 3/3 |
| wagoodman/dive | 6.6 | 8.1 | 1.23 | 13.7 | 21.6 | 1070 | 1298 | ok | 3/3 |
| zeromicro/go-zero | 2.1 | 0.3 | 0.15 | 2.3 | 0.2 | 351 | 83 | ok | 3/3 |

## rerun

| repo | go test wall s | vxtest wall s | ratio | go CPU s | vxtest CPU s | go mem MB | vxtest mem MB | parity | reps |
|---|---|---|---|---|---|---|---|---|---|
| TheAlgorithms/Go | 0.7 | 0.2 | 0.26 | 0.7 | 0.1 | 199 | 59 | ok | 3/3 |
| beego/beego | 11.8 | 18.2 | 1.54 | 4.5 | 1.5 | 622 | 541 | ok | 3/3 |
| caddyserver/caddy | 1.4 | 0.6 | 0.41 | 1.8 | 0.5 | 304 | 148 | ok | 3/3 |
| charmbracelet/bubbletea | 0.4 | 0.2 | 0.45 | 0.5 | 0.1 | 101 | 44 | ok | 3/3 |
| cli/cli | 3.8 | 0.5 | 0.14 | 6.0 | 0.4 | 1126 | 152 | ok | 3/3 |
| derailed/k9s | 5.2 | 27.8 | 5.35 | 5.1 | 78.3 | 1612 | 6491 | ok | 3/3 |
| evanw/esbuild | 0.7 | 0.2 | 0.29 | 0.8 | 0.1 | 145 | 108 | ok | 3/3 |
| fatedier/frp | 2.3 | 0.4 | 0.18 | 4.3 | 0.3 | 599 | 114 | ok | 3/3 |
| gin-gonic/gin | 1.9 | 0.2 | 0.09 | 1.8 | 0.1 | 462 | 45 | ok | 3/3 |
| gitleaks/gitleaks | 0.6 | 0.2 | 0.36 | 0.6 | 0.1 | 154 | 53 | ok | 3/3 |
| go-playground/validator | 0.5 | 0.2 | 0.44 | 0.7 | 0.2 | 112 | 60 | ok | 3/3 |
| gofiber/fiber | 37.5 | 0.7 | 0.02 | 7.4 | 0.9 | 737 | 220 | ok | 3/3 |
| gohugoio/hugo | 7.0 | 4.2 | 0.59 | 11.1 | 9.9 | 1471 | 682 | ok | 3/3 |
| helm/helm | 3.7 | 28.2 | 7.59 | 7.6 | 14.5 | 1142 | 366 | ok | 3/3 |
| jesseduffield/lazygit | 3.3 | 0.3 | 0.09 | 9.6 | 0.3 | 750 | 89 | ok | 3/3 |
| junegunn/fzf | 0.6 | 0.1 | 0.21 | 0.6 | 0.1 | 213 | 44 | ok | 3/3 |
| labstack/echo | 0.5 | 0.1 | 0.27 | 0.4 | 0.1 | 125 | 56 | ok | 3/3 |
| nektos/act | 27.7 | 32.0 | 1.16 | 22.8 | 25.9 | 718 | 372 | ok | 3/3 |
| restic/restic | 2.6 | 11.1 | 4.25 | 3.1 | 13.5 | 455 | 339 | ok | 3/3 |
| robertkrimen/otto | 0.9 | 1.7 | 1.93 | 1.1 | 2.9 | 300 | 361 | ok | 3/3 |
| spf13/cobra | 0.7 | 0.1 | 0.21 | 0.6 | 0.1 | 200 | 44 | ok | 3/3 |
| spf13/viper | 0.4 | 0.1 | 0.32 | 0.5 | 0.1 | 120 | 39 | ok | 3/3 |
| syncthing/syncthing | 1.4 | 36.1 | 25.99 | 2.1 | 27.9 | 254 | 1218 | DIFF | 3/3 |
| wagoodman/dive | 5.6 | 3.7 | 0.66 | 4.9 | 2.4 | 737 | 270 | ok | 3/3 |
| zeromicro/go-zero | 1.6 | 0.3 | 0.16 | 2.2 | 0.2 | 353 | 77 | ok | 3/3 |

## Losses (vxtest slower than go test)

- syncthing/syncthing rerun: ratio 25.99 (go 1.4s, vxtest 36.1s)
    - vxtbench-r1-syncthing__syncthing vxtest phases: test 34.2s wall/15.9s cpu (40/46 cached), link 8.2s wall/5.6s cpu (15/19 cached), vet 1.6s wall/0.0s cpu (4116/4116 cached), compile 0.9s wall/0.8s cpu (4212/4227 cached); likely cause: test phase dominates (76%)
    - vxtbench-r2-syncthing__syncthing vxtest phases: test 33.6s wall/15.0s cpu (40/46 cached), link 7.8s wall/5.6s cpu (15/19 cached), vet 1.4s wall/0.0s cpu (4116/4116 cached), compile 0.8s wall/0.6s cpu (4212/4227 cached); likely cause: test phase dominates (77%)
    - vxtbench-r3-syncthing__syncthing vxtest phases: test 35.5s wall/15.8s cpu (40/46 cached), link 8.5s wall/5.5s cpu (15/19 cached), vet 1.6s wall/0.0s cpu (4116/4116 cached), compile 0.8s wall/0.7s cpu (4212/4227 cached); likely cause: test phase dominates (76%)
- helm/helm rerun: ratio 7.59 (go 3.7s, vxtest 28.2s)
    - vxtbench-r1-helm__helm vxtest phases: test 46.1s wall/12.9s cpu (57/60 cached), select 0.2s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (3/3 cached); likely cause: test phase dominates (100%)
    - vxtbench-r2-helm__helm vxtest phases: test 43.9s wall/9.8s cpu (57/60 cached), select 0.2s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (3/3 cached); likely cause: test phase dominates (100%)
    - vxtbench-r3-helm__helm vxtest phases: test 57.8s wall/28.7s cpu (56/60 cached), select 0.2s wall/0.2s cpu (0/1 cached), link 0.0s wall/0.0s cpu (4/4 cached); likely cause: test phase dominates (100%)
- derailed/k9s rerun: ratio 5.35 (go 5.2s, vxtest 27.8s)
    - vxtbench-r1-derailed__k9s vxtest phases: link 99.0s wall/87.5s cpu (0/9 cached), test 4.3s wall/1.5s cpu (12/21 cached), vet 1.5s wall/0.0s cpu (2629/2629 cached), select 0.4s wall/0.3s cpu (0/1 cached); likely cause: link phase dominates (94%)
    - vxtbench-r2-derailed__k9s vxtest phases: link 66.7s wall/62.1s cpu (0/9 cached), test 3.6s wall/0.9s cpu (12/21 cached), vet 0.7s wall/0.0s cpu (2629/2629 cached), select 0.2s wall/0.2s cpu (0/1 cached); likely cause: link phase dominates (94%)
    - vxtbench-r3-derailed__k9s vxtest phases: link 83.2s wall/72.4s cpu (0/9 cached), test 3.7s wall/1.0s cpu (12/21 cached), vet 1.1s wall/0.0s cpu (2629/2629 cached), select 0.3s wall/0.2s cpu (0/1 cached); likely cause: link phase dominates (94%)
- restic/restic rerun: ratio 4.25 (go 2.6s, vxtest 11.1s)
    - vxtbench-r1-restic__restic vxtest phases: test 6.1s wall/8.2s cpu (52/53 cached), select 0.9s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (88%)
    - vxtbench-r2-restic__restic vxtest phases: test 4.8s wall/6.5s cpu (52/53 cached), select 0.1s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (97%)
    - vxtbench-r3-restic__restic vxtest phases: test 6.3s wall/8.5s cpu (52/53 cached), select 0.2s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (97%)
- derailed/k9s pr-warm: ratio 2.34 (go 12.9s, vxtest 30.3s)
    - vxtbench-r1-derailed__k9s vxtest phases: link 98.7s wall/87.2s cpu (0/9 cached), compile 10.7s wall/15.3s cpu (2634/2639 cached), test 4.4s wall/1.5s cpu (0/9 cached), vet 3.6s wall/2.3s cpu (2620/2629 cached); likely cause: link phase dominates (84%)
    - vxtbench-r2-derailed__k9s vxtest phases: link 68.1s wall/61.2s cpu (0/9 cached), compile 7.8s wall/10.6s cpu (2634/2639 cached), test 3.7s wall/0.9s cpu (0/9 cached), vet 2.1s wall/1.5s cpu (2620/2629 cached); likely cause: link phase dominates (83%)
    - vxtbench-r3-derailed__k9s vxtest phases: link 80.3s wall/69.4s cpu (0/9 cached), compile 7.5s wall/10.4s cpu (2634/2639 cached), test 3.7s wall/1.0s cpu (0/9 cached), vet 2.4s wall/1.5s cpu (2620/2629 cached); likely cause: link phase dominates (85%)
- robertkrimen/otto rerun: ratio 1.93 (go 0.9s, vxtest 1.7s)
    - vxtbench-r1-robertkrimen__otto vxtest phases: link 1.0s wall/1.0s cpu (0/3 cached), vet 0.8s wall/0.8s cpu (729/732 cached), select 0.1s wall/0.0s cpu (0/1 cached), compile 0.0s wall/0.0s cpu (765/765 cached); likely cause: link phase dominates (53%)
    - vxtbench-r2-robertkrimen__otto vxtest phases: link 0.9s wall/0.9s cpu (0/3 cached), vet 0.6s wall/0.8s cpu (729/732 cached), select 0.1s wall/0.0s cpu (0/1 cached), compile 0.0s wall/0.0s cpu (765/765 cached); likely cause: link phase dominates (55%)
    - vxtbench-r3-robertkrimen__otto vxtest phases: link 1.2s wall/1.0s cpu (0/3 cached), vet 0.9s wall/0.9s cpu (729/732 cached), select 0.1s wall/0.0s cpu (0/1 cached), compile 0.0s wall/0.0s cpu (765/765 cached); likely cause: link phase dominates (55%)
- fatedier/frp full-cold: ratio 1.66 (go 57.2s, vxtest 95.0s)
    - vxtbench-r1-fatedier__frp vxtest phases: compile 621.7s wall/258.4s cpu (435/1430 cached), vet 110.1s wall/35.0s cpu (621/1373 cached), link 38.6s wall/19.2s cpu (0/43 cached), test 13.8s wall/5.7s cpu (0/43 cached); likely cause: compile phase dominates (79%)
    - vxtbench-r2-fatedier__frp vxtest phases: compile 701.2s wall/284.8s cpu (403/1430 cached), vet 120.1s wall/40.3s cpu (639/1373 cached), link 41.4s wall/20.9s cpu (0/43 cached), test 12.2s wall/5.7s cpu (0/43 cached); likely cause: compile phase dominates (80%)
    - vxtbench-r3-fatedier__frp vxtest phases: compile 707.5s wall/287.5s cpu (413/1430 cached), vet 125.5s wall/41.3s cpu (631/1373 cached), link 46.1s wall/22.7s cpu (0/43 cached), test 13.4s wall/6.2s cpu (0/43 cached); likely cause: compile phase dominates (79%)
- zeromicro/go-zero full-cold: ratio 1.64 (go 134.8s, vxtest 220.9s)
    - vxtbench-r1-zeromicro__go-zero vxtest phases: compile 1648.3s wall/595.7s cpu (2921/4868 cached), vet 411.6s wall/130.4s cpu (2795/4750 cached), link 196.1s wall/60.7s cpu (0/90 cached), test 87.4s wall/5.2s cpu (0/90 cached); likely cause: compile phase dominates (70%)
    - vxtbench-r2-zeromicro__go-zero vxtest phases: compile 1628.0s wall/578.5s cpu (2851/4868 cached), test 685.3s wall/5.5s cpu (0/90 cached), vet 385.2s wall/123.0s cpu (2808/4750 cached), link 186.3s wall/55.9s cpu (0/90 cached); likely cause: compile phase dominates (56%)
    - vxtbench-r3-zeromicro__go-zero vxtest phases: compile 1621.8s wall/583.3s cpu (2828/4868 cached), vet 344.9s wall/109.4s cpu (2785/4750 cached), link 173.5s wall/49.0s cpu (0/90 cached), test 83.3s wall/4.1s cpu (0/90 cached); likely cause: compile phase dominates (73%)
- fatedier/frp pr-cold: ratio 1.60 (go 56.7s, vxtest 90.5s)
    - vxtbench-r1-fatedier__frp vxtest phases: compile 631.8s wall/256.8s cpu (361/1346 cached), vet 107.8s wall/34.6s cpu (588/1307 cached), link 30.0s wall/13.7s cpu (0/25 cached), test 10.5s wall/4.9s cpu (0/25 cached); likely cause: compile phase dominates (81%)
    - vxtbench-r2-fatedier__frp vxtest phases: compile 697.2s wall/278.1s cpu (381/1346 cached), vet 120.4s wall/39.5s cpu (578/1307 cached), link 30.5s wall/14.2s cpu (0/25 cached), test 9.9s wall/5.0s cpu (0/25 cached); likely cause: compile phase dominates (81%)
    - vxtbench-r3-fatedier__frp vxtest phases: compile 682.5s wall/273.4s cpu (387/1346 cached), vet 125.0s wall/40.1s cpu (578/1307 cached), link 32.5s wall/15.2s cpu (0/25 cached), test 12.5s wall/6.2s cpu (0/25 cached); likely cause: compile phase dominates (80%)
- zeromicro/go-zero pr-cold: ratio 1.56 (go 135.6s, vxtest 211.1s)
    - vxtbench-r1-zeromicro__go-zero vxtest phases: compile 1712.9s wall/610.0s cpu (2898/4868 cached), vet 402.4s wall/129.6s cpu (2784/4750 cached), link 200.1s wall/61.0s cpu (0/90 cached), test 87.1s wall/5.4s cpu (0/90 cached); likely cause: compile phase dominates (71%)
    - vxtbench-r2-zeromicro__go-zero vxtest phases: compile 1604.9s wall/574.5s cpu (2870/4868 cached), vet 397.6s wall/127.0s cpu (2706/4750 cached), link 182.5s wall/55.8s cpu (0/90 cached), test 85.1s wall/4.6s cpu (0/90 cached); likely cause: compile phase dominates (71%)
    - vxtbench-r3-zeromicro__go-zero vxtest phases: compile 1604.9s wall/577.0s cpu (2859/4868 cached), vet 336.8s wall/107.3s cpu (2790/4750 cached), link 170.2s wall/48.0s cpu (0/90 cached), test 81.6s wall/4.0s cpu (0/90 cached); likely cause: compile phase dominates (73%)
- beego/beego rerun: ratio 1.54 (go 11.8s, vxtest 18.2s)
    - vxtbench-r1-beego__beego vxtest phases: test 37.5s wall/0.1s cpu (38/52 cached), link 1.4s wall/0.8s cpu (13/15 cached), vet 0.1s wall/0.0s cpu (247/247 cached), select 0.1s wall/0.0s cpu (0/1 cached); likely cause: test phase dominates (96%)
    - vxtbench-r2-beego__beego vxtest phases: test 37.4s wall/0.1s cpu (38/52 cached), link 1.3s wall/0.9s cpu (13/15 cached), select 0.1s wall/0.0s cpu (0/1 cached), vet 0.1s wall/0.0s cpu (247/247 cached); likely cause: test phase dominates (96%)
    - vxtbench-r3-beego__beego vxtest phases: test 77.6s wall/0.6s cpu (37/52 cached), link 1.9s wall/1.1s cpu (14/16 cached), vet 0.3s wall/0.0s cpu (247/247 cached), select 0.2s wall/0.1s cpu (0/1 cached); likely cause: test phase dominates (97%)
- wagoodman/dive full-cold: ratio 1.50 (go 59.5s, vxtest 89.3s)
    - vxtbench-r1-wagoodman__dive vxtest phases: compile 368.9s wall/193.4s cpu (271/1552 cached), vet 77.9s wall/37.7s cpu (415/1526 cached), link 23.6s wall/17.1s cpu (0/20 cached), test 8.1s wall/3.7s cpu (0/20 cached); likely cause: compile phase dominates (77%)
    - vxtbench-r2-wagoodman__dive vxtest phases: compile 488.5s wall/253.6s cpu (298/1552 cached), vet 101.2s wall/49.1s cpu (419/1526 cached), link 25.5s wall/19.8s cpu (0/20 cached), test 17.3s wall/4.7s cpu (0/20 cached); likely cause: compile phase dominates (77%)
    - vxtbench-r3-wagoodman__dive vxtest phases: compile 484.6s wall/253.2s cpu (298/1552 cached), vet 102.3s wall/48.4s cpu (415/1526 cached), link 27.3s wall/20.0s cpu (0/20 cached), test 8.8s wall/4.7s cpu (0/20 cached); likely cause: compile phase dominates (78%)
- caddyserver/caddy full-cold: ratio 1.46 (go 98.0s, vxtest 143.6s)
    - vxtbench-r1-caddyserver__caddy vxtest phases: compile 590.9s wall/338.0s cpu (420/2121 cached), vet 122.8s wall/55.0s cpu (500/2082 cached), link 63.6s wall/42.4s cpu (0/33 cached), test 35.0s wall/15.5s cpu (0/33 cached); likely cause: compile phase dominates (73%)
    - vxtbench-r2-caddyserver__caddy vxtest phases: compile 938.1s wall/529.5s cpu (397/2121 cached), vet 194.4s wall/87.0s cpu (464/2082 cached), link 82.8s wall/52.7s cpu (0/33 cached), test 47.1s wall/24.0s cpu (0/33 cached); likely cause: compile phase dominates (74%)
    - vxtbench-r3-caddyserver__caddy vxtest phases: compile 682.8s wall/388.1s cpu (434/2121 cached), vet 142.7s wall/64.1s cpu (457/2082 cached), link 70.7s wall/47.5s cpu (0/33 cached), test 42.6s wall/18.0s cpu (0/33 cached); likely cause: compile phase dominates (73%)
- cli/cli full-cold: ratio 1.43 (go 123.3s, vxtest 176.2s)
    - vxtbench-r1-cli__cli vxtest phases: compile 1351.0s wall/501.4s cpu (12097/14451 cached), link 472.4s wall/200.1s cpu (0/267 cached), vet 292.5s wall/91.0s cpu (12181/13997 cached), test 59.1s wall/16.6s cpu (0/267 cached); likely cause: compile phase dominates (62%)
    - vxtbench-r2-cli__cli vxtest phases: compile 891.3s wall/334.5s cpu (12122/14451 cached), link 355.3s wall/148.1s cpu (0/267 cached), vet 186.7s wall/56.9s cpu (12214/13997 cached), test 43.8s wall/10.1s cpu (0/267 cached); likely cause: compile phase dominates (60%)
    - vxtbench-r3-cli__cli vxtest phases: compile 1064.1s wall/396.4s cpu (12081/14451 cached), link 385.8s wall/164.2s cpu (0/267 cached), vet 231.5s wall/71.1s cpu (12198/13997 cached), test 58.2s wall/13.4s cpu (0/267 cached); likely cause: compile phase dominates (61%)
- cli/cli pr-cold: ratio 1.43 (go 122.5s, vxtest 175.0s)
    - vxtbench-r1-cli__cli vxtest phases: compile 1383.3s wall/508.3s cpu (12043/14403 cached), link 486.2s wall/195.5s cpu (0/249 cached), vet 291.1s wall/89.1s cpu (12187/13967 cached), test 98.8s wall/20.5s cpu (0/249 cached); likely cause: compile phase dominates (61%)
    - vxtbench-r2-cli__cli vxtest phases: compile 918.3s wall/340.5s cpu (12055/14403 cached), link 349.8s wall/141.6s cpu (0/249 cached), vet 183.8s wall/56.1s cpu (12160/13967 cached), test 66.6s wall/12.2s cpu (0/249 cached); likely cause: compile phase dominates (60%)
    - vxtbench-r3-cli__cli vxtest phases: compile 1069.7s wall/394.6s cpu (12117/14403 cached), link 373.0s wall/157.1s cpu (0/249 cached), vet 229.5s wall/69.8s cpu (12183/13967 cached), test 89.6s wall/15.6s cpu (0/249 cached); likely cause: compile phase dominates (61%)
- TheAlgorithms/Go full-cold: ratio 1.37 (go 53.8s, vxtest 73.7s)
    - vxtbench-r1-TheAlgorithms__Go vxtest phases: compile 95.1s wall/60.3s cpu (22/499 cached), test 80.2s wall/77.7s cpu (0/95 cached), link 23.2s wall/15.1s cpu (0/95 cached), vet 18.0s wall/8.0s cpu (35/324 cached); likely cause: compile phase dominates (44%)
    - vxtbench-r2-TheAlgorithms__Go vxtest phases: test 129.8s wall/139.2s cpu (0/95 cached), compile 78.9s wall/48.8s cpu (31/499 cached), link 25.1s wall/15.0s cpu (0/95 cached), vet 15.4s wall/7.1s cpu (22/324 cached); likely cause: test phase dominates (52%)
    - vxtbench-r3-TheAlgorithms__Go vxtest phases: compile 66.9s wall/42.8s cpu (47/499 cached), test 60.1s wall/57.6s cpu (0/95 cached), link 18.7s wall/11.9s cpu (0/95 cached), vet 12.0s wall/5.5s cpu (31/324 cached); likely cause: compile phase dominates (42%)
- helm/helm pr-cold: ratio 1.35 (go 199.8s, vxtest 270.4s)
    - vxtbench-r1-helm__helm vxtest phases: compile 1479.2s wall/692.5s cpu (1631/3788 cached), vet 246.2s wall/111.4s cpu (1805/3708 cached), link 145.6s wall/95.8s cpu (0/60 cached), test 104.3s wall/32.3s cpu (0/60 cached); likely cause: compile phase dominates (75%)
    - vxtbench-r2-helm__helm vxtest phases: compile 1208.9s wall/555.9s cpu (1640/3788 cached), vet 220.4s wall/94.3s cpu (1751/3708 cached), link 136.2s wall/90.8s cpu (0/60 cached), test 99.7s wall/25.7s cpu (0/60 cached); likely cause: compile phase dominates (73%)
    - vxtbench-r3-helm__helm vxtest phases: compile 1601.9s wall/743.5s cpu (1633/3788 cached), vet 279.2s wall/122.8s cpu (1766/3708 cached), link 153.4s wall/100.6s cpu (0/60 cached), test 110.0s wall/34.5s cpu (0/60 cached); likely cause: compile phase dominates (75%)
- helm/helm full-cold: ratio 1.32 (go 201.1s, vxtest 265.4s)
    - vxtbench-r1-helm__helm vxtest phases: compile 1460.8s wall/678.9s cpu (1632/3788 cached), vet 243.6s wall/110.6s cpu (1803/3708 cached), link 144.9s wall/94.3s cpu (0/60 cached), test 100.1s wall/31.2s cpu (0/60 cached); likely cause: compile phase dominates (75%)
    - vxtbench-r2-helm__helm vxtest phases: compile 1282.7s wall/587.0s cpu (1648/3788 cached), vet 215.7s wall/94.4s cpu (1793/3708 cached), link 143.5s wall/93.8s cpu (0/60 cached), test 94.3s wall/24.8s cpu (0/60 cached); likely cause: compile phase dominates (74%)
    - vxtbench-r3-helm__helm vxtest phases: compile 1596.2s wall/740.4s cpu (1636/3788 cached), vet 271.0s wall/120.9s cpu (1811/3708 cached), link 150.6s wall/100.0s cpu (0/60 cached), test 97.9s wall/28.3s cpu (0/60 cached); likely cause: compile phase dominates (75%)
- wagoodman/dive pr-warm: ratio 1.23 (go 6.6s, vxtest 8.1s)
    - vxtbench-r1-wagoodman__dive vxtest phases: link 12.3s wall/9.2s cpu (0/9 cached), test 6.5s wall/3.1s cpu (0/9 cached), compile 2.2s wall/2.1s cpu (853/867 cached), vet 1.0s wall/0.5s cpu (847/857 cached); likely cause: link phase dominates (55%)
    - vxtbench-r2-wagoodman__dive vxtest phases: link 14.5s wall/11.1s cpu (0/9 cached), test 7.3s wall/3.8s cpu (0/9 cached), compile 2.9s wall/2.8s cpu (853/867 cached), vet 1.4s wall/0.7s cpu (847/857 cached); likely cause: link phase dominates (55%)
    - vxtbench-r3-wagoodman__dive vxtest phases: link 14.1s wall/10.6s cpu (0/9 cached), test 6.8s wall/3.8s cpu (0/9 cached), compile 3.0s wall/2.8s cpu (853/867 cached), vet 1.5s wall/0.7s cpu (847/857 cached); likely cause: link phase dominates (55%)
- restic/restic pr-warm: ratio 1.18 (go 18.1s, vxtest 21.4s)
    - vxtbench-r1-restic__restic vxtest phases: test 20.9s wall/17.1s cpu (4/19 cached), compile 16.1s wall/14.7s cpu (957/1002 cached), link 13.6s wall/7.6s cpu (1/15 cached), vet 4.5s wall/2.5s cpu (945/983 cached); likely cause: test phase dominates (37%)
    - vxtbench-r2-restic__restic vxtest phases: test 17.3s wall/13.7s cpu (4/19 cached), compile 13.2s wall/12.1s cpu (957/1002 cached), link 11.5s wall/6.4s cpu (1/15 cached), vet 4.0s wall/2.1s cpu (945/983 cached); likely cause: test phase dominates (37%)
    - vxtbench-r3-restic__restic vxtest phases: test 23.4s wall/18.7s cpu (4/19 cached), compile 18.9s wall/17.2s cpu (957/1002 cached), link 15.4s wall/7.8s cpu (1/15 cached), vet 5.1s wall/2.8s cpu (945/983 cached); likely cause: test phase dominates (37%)
- derailed/k9s pr-cold: ratio 1.18 (go 190.7s, vxtest 224.8s)
    - vxtbench-r1-derailed__k9s vxtest phases: compile 1387.4s wall/926.0s cpu (342/3407 cached), vet 239.6s wall/166.9s cpu (733/3384 cached), link 129.4s wall/113.4s cpu (0/18 cached), test 6.1s wall/1.9s cpu (0/18 cached); likely cause: compile phase dominates (79%)
    - vxtbench-r2-derailed__k9s vxtest phases: compile 891.0s wall/601.6s cpu (330/3407 cached), vet 151.1s wall/104.6s cpu (733/3384 cached), link 102.3s wall/91.3s cpu (0/18 cached), test 5.1s wall/1.2s cpu (0/18 cached); likely cause: compile phase dominates (77%)
    - vxtbench-r3-derailed__k9s vxtest phases: compile 869.2s wall/585.8s cpu (365/3407 cached), vet 158.6s wall/109.2s cpu (733/3384 cached), link 106.9s wall/93.6s cpu (0/18 cached), test 5.0s wall/1.2s cpu (0/18 cached); likely cause: compile phase dominates (76%)
- spf13/cobra pr-warm: ratio 1.17 (go 2.3s, vxtest 2.7s)
    - vxtbench-r1-spf13__cobra vxtest phases: compile 1.2s wall/2.4s cpu (147/153 cached), test 0.8s wall/0.9s cpu (0/2 cached), link 0.7s wall/0.5s cpu (0/2 cached), vet 0.4s wall/0.3s cpu (97/101 cached); likely cause: compile phase dominates (37%)
    - vxtbench-r2-spf13__cobra vxtest phases: compile 1.4s wall/2.7s cpu (147/153 cached), test 1.0s wall/1.1s cpu (0/2 cached), link 0.7s wall/0.5s cpu (0/2 cached), vet 0.4s wall/0.4s cpu (97/101 cached); likely cause: compile phase dominates (39%)
    - vxtbench-r3-spf13__cobra vxtest phases: compile 1.3s wall/2.6s cpu (147/153 cached), test 1.0s wall/1.1s cpu (0/2 cached), link 0.8s wall/0.6s cpu (0/2 cached), vet 0.5s wall/0.4s cpu (97/101 cached); likely cause: compile phase dominates (37%)
- syncthing/syncthing pr-cold: ratio 1.17 (go 130.7s, vxtest 152.4s)
    - vxtbench-r1-syncthing__syncthing vxtest phases: compile 397.2s wall/231.5s cpu (3579/4379 cached), vet 80.5s wall/34.4s cpu (3541/4230 cached), test 66.3s wall/23.0s cpu (0/46 cached), link 39.6s wall/26.4s cpu (15/59 cached); likely cause: compile phase dominates (68%)
    - vxtbench-r2-syncthing__syncthing vxtest phases: compile 383.0s wall/224.7s cpu (3573/4379 cached), vet 77.5s wall/33.0s cpu (3539/4230 cached), test 66.3s wall/21.7s cpu (0/46 cached), link 37.7s wall/26.3s cpu (15/59 cached); likely cause: compile phase dominates (68%)
    - vxtbench-r3-syncthing__syncthing vxtest phases: compile 397.5s wall/232.0s cpu (3589/4379 cached), vet 83.5s wall/35.4s cpu (3540/4230 cached), test 68.5s wall/23.5s cpu (0/46 cached), link 39.3s wall/26.8s cpu (15/59 cached); likely cause: compile phase dominates (67%)
- nektos/act rerun: ratio 1.16 (go 27.7s, vxtest 32.0s)
    - vxtbench-r1-nektos__act vxtest phases: test 27.8s wall/20.1s cpu (13/14 cached), select 0.1s wall/0.0s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (100%)
    - vxtbench-r2-nektos__act vxtest phases: test 31.6s wall/22.2s cpu (13/14 cached), select 0.1s wall/0.0s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (100%)
    - vxtbench-r3-nektos__act vxtest phases: test 43.7s wall/27.0s cpu (13/14 cached), select 0.2s wall/0.1s cpu (0/1 cached), link 0.0s wall/0.0s cpu (1/1 cached); likely cause: test phase dominates (100%)
- syncthing/syncthing full-cold: ratio 1.16 (go 132.7s, vxtest 153.4s)
    - vxtbench-r1-syncthing__syncthing vxtest phases: compile 417.0s wall/241.8s cpu (3574/4379 cached), vet 87.9s wall/36.4s cpu (3531/4230 cached), test 66.0s wall/23.0s cpu (0/46 cached), link 39.3s wall/27.1s cpu (15/59 cached); likely cause: compile phase dominates (68%)
    - vxtbench-r2-syncthing__syncthing vxtest phases: compile 390.7s wall/230.0s cpu (3578/4379 cached), vet 80.2s wall/33.1s cpu (3541/4230 cached), test 65.5s wall/21.6s cpu (0/46 cached), link 39.2s wall/26.9s cpu (15/59 cached); likely cause: compile phase dominates (68%)
    - vxtbench-r3-syncthing__syncthing vxtest phases: compile 405.6s wall/234.7s cpu (3586/4379 cached), vet 82.8s wall/35.2s cpu (3535/4230 cached), test 65.3s wall/23.0s cpu (0/46 cached), link 38.6s wall/26.4s cpu (15/59 cached); likely cause: compile phase dominates (68%)
- gofiber/fiber pr-cold: ratio 1.15 (go 110.7s, vxtest 127.8s)
    - vxtbench-r1-gofiber__fiber vxtest phases: compile 377.8s wall/246.3s cpu (215/864 cached), test 192.0s wall/64.1s cpu (0/76 cached), vet 72.9s wall/33.6s cpu (266/778 cached), link 66.4s wall/37.1s cpu (0/76 cached); likely cause: compile phase dominates (53%)
    - vxtbench-r2-gofiber__fiber vxtest phases: compile 374.5s wall/242.4s cpu (229/864 cached), test 193.3s wall/68.0s cpu (0/76 cached), vet 71.2s wall/33.6s cpu (245/778 cached), link 68.2s wall/36.2s cpu (0/76 cached); likely cause: compile phase dominates (53%)
    - vxtbench-r3-gofiber__fiber vxtest phases: compile 389.1s wall/253.2s cpu (203/864 cached), test 189.1s wall/64.0s cpu (0/76 cached), vet 80.9s wall/37.4s cpu (238/778 cached), link 70.1s wall/38.4s cpu (0/76 cached); likely cause: compile phase dominates (53%)
- derailed/k9s full-cold: ratio 1.15 (go 197.8s, vxtest 227.8s)
    - vxtbench-r1-derailed__k9s vxtest phases: compile 1364.4s wall/916.8s cpu (383/3413 cached), vet 243.6s wall/169.9s cpu (733/3387 cached), link 140.9s wall/123.1s cpu (0/21 cached), test 7.0s wall/2.6s cpu (0/21 cached); likely cause: compile phase dominates (78%)
    - vxtbench-r2-derailed__k9s vxtest phases: compile 868.9s wall/596.5s cpu (373/3413 cached), vet 147.1s wall/102.3s cpu (733/3387 cached), link 99.6s wall/88.8s cpu (0/21 cached), test 5.6s wall/1.6s cpu (0/21 cached); likely cause: compile phase dominates (77%)
    - vxtbench-r3-derailed__k9s vxtest phases: compile 889.0s wall/596.7s cpu (362/3413 cached), vet 158.1s wall/107.9s cpu (733/3387 cached), link 106.4s wall/94.1s cpu (0/21 cached), test 5.5s wall/1.6s cpu (0/21 cached); likely cause: compile phase dominates (77%)
- gofiber/fiber full-cold: ratio 1.15 (go 109.6s, vxtest 125.9s)
    - vxtbench-r1-gofiber__fiber vxtest phases: compile 386.6s wall/249.7s cpu (196/864 cached), test 192.4s wall/69.7s cpu (0/76 cached), vet 76.5s wall/34.5s cpu (239/778 cached), link 66.4s wall/37.1s cpu (0/76 cached); likely cause: compile phase dominates (54%)
    - vxtbench-r2-gofiber__fiber vxtest phases: compile 371.2s wall/239.3s cpu (224/864 cached), test 194.4s wall/68.7s cpu (0/76 cached), vet 68.8s wall/32.3s cpu (261/778 cached), link 68.2s wall/35.7s cpu (0/76 cached); likely cause: compile phase dominates (53%)
    - vxtbench-r3-gofiber__fiber vxtest phases: compile 391.0s wall/253.2s cpu (200/864 cached), test 191.3s wall/66.2s cpu (0/76 cached), vet 73.3s wall/35.5s cpu (245/778 cached), link 68.0s wall/38.2s cpu (0/76 cached); likely cause: compile phase dominates (54%)
- gitleaks/gitleaks pr-warm: ratio 1.15 (go 1.9s, vxtest 2.2s)
    - vxtbench-r1-gitleaks__gitleaks vxtest phases: link 1.5s wall/1.3s cpu (0/3 cached), test 0.7s wall/0.8s cpu (0/3 cached), compile 0.6s wall/0.8s cpu (409/416 cached), vet 0.3s wall/0.2s cpu (400/405 cached); likely cause: link phase dominates (47%)
    - vxtbench-r2-gitleaks__gitleaks vxtest phases: link 2.0s wall/1.2s cpu (0/3 cached), test 0.6s wall/0.7s cpu (0/3 cached), compile 0.6s wall/0.7s cpu (409/416 cached), vet 0.4s wall/0.2s cpu (400/405 cached); likely cause: link phase dominates (54%)
    - vxtbench-r3-gitleaks__gitleaks vxtest phases: link 2.2s wall/1.7s cpu (0/3 cached), test 0.9s wall/1.1s cpu (0/3 cached), compile 0.8s wall/1.2s cpu (409/416 cached), vet 0.5s wall/0.3s cpu (400/405 cached); likely cause: link phase dominates (48%)
- nektos/act pr-warm: ratio 1.12 (go 30.4s, vxtest 34.0s)
    - vxtbench-r1-nektos__act vxtest phases: test 31.8s wall/21.8s cpu (1/7 cached), link 5.4s wall/3.5s cpu (1/6 cached), compile 4.3s wall/5.8s cpu (619/626 cached), vet 1.1s wall/0.7s cpu (613/619 cached); likely cause: test phase dominates (74%)
    - vxtbench-r2-nektos__act vxtest phases: test 36.7s wall/25.1s cpu (1/7 cached), link 6.9s wall/4.2s cpu (1/6 cached), compile 5.0s wall/6.6s cpu (619/626 cached), vet 1.6s wall/0.9s cpu (613/619 cached); likely cause: test phase dominates (73%)
    - vxtbench-r3-nektos__act vxtest phases: test 42.8s wall/29.6s cpu (1/7 cached), link 7.7s wall/4.6s cpu (1/6 cached), compile 6.0s wall/8.2s cpu (619/626 cached), vet 1.8s wall/1.0s cpu (613/619 cached); likely cause: test phase dominates (73%)
- nektos/act pr-cold: ratio 1.10 (go 59.0s, vxtest 65.2s)
    - vxtbench-r1-nektos__act vxtest phases: compile 77.8s wall/79.9s cpu (0/639 cached), test 32.8s wall/21.9s cpu (0/11 cached), vet 17.0s wall/14.3s cpu (1/626 cached), link 6.7s wall/5.2s cpu (0/11 cached); likely cause: compile phase dominates (58%)
    - vxtbench-r2-nektos__act vxtest phases: compile 91.5s wall/94.5s cpu (0/639 cached), test 37.8s wall/25.0s cpu (0/11 cached), vet 23.2s wall/19.8s cpu (1/626 cached), link 8.6s wall/6.7s cpu (0/11 cached); likely cause: compile phase dominates (57%)
    - vxtbench-r3-nektos__act vxtest phases: compile 111.5s wall/114.2s cpu (0/639 cached), test 43.9s wall/29.7s cpu (0/11 cached), vet 25.1s wall/21.3s cpu (1/626 cached), link 10.2s wall/7.0s cpu (0/11 cached); likely cause: compile phase dominates (58%)
- spf13/viper pr-warm: ratio 1.10 (go 1.4s, vxtest 1.6s)
    - vxtbench-r1-spf13__viper vxtest phases: link 2.5s wall/1.8s cpu (0/5 cached), compile 1.0s wall/1.3s cpu (262/278 cached), vet 0.5s wall/0.4s cpu (253/264 cached), select 0.1s wall/0.0s cpu (0/1 cached); likely cause: link phase dominates (60%)
    - vxtbench-r2-spf13__viper vxtest phases: link 1.7s wall/1.2s cpu (0/5 cached), compile 0.7s wall/0.9s cpu (262/278 cached), vet 0.3s wall/0.2s cpu (253/264 cached), select 0.1s wall/0.0s cpu (0/1 cached); likely cause: link phase dominates (59%)
    - vxtbench-r3-spf13__viper vxtest phases: link 2.5s wall/1.8s cpu (0/5 cached), compile 1.1s wall/1.5s cpu (262/278 cached), vet 0.6s wall/0.4s cpu (253/264 cached), select 0.1s wall/0.0s cpu (0/1 cached); likely cause: link phase dominates (57%)
- restic/restic pr-cold: ratio 1.10 (go 84.8s, vxtest 92.9s)
    - vxtbench-r1-restic__restic vxtest phases: compile 282.5s wall/235.3s cpu (201/1391 cached), vet 57.6s wall/41.3s cpu (215/1324 cached), link 32.0s wall/21.1s cpu (0/53 cached), test 30.2s wall/18.8s cpu (0/53 cached); likely cause: compile phase dominates (70%)
    - vxtbench-r2-restic__restic vxtest phases: compile 234.5s wall/193.7s cpu (199/1391 cached), vet 46.2s wall/33.2s cpu (215/1324 cached), link 27.2s wall/18.2s cpu (0/53 cached), test 26.2s wall/15.9s cpu (0/53 cached); likely cause: compile phase dominates (70%)
    - vxtbench-r3-restic__restic vxtest phases: compile 328.1s wall/275.0s cpu (197/1391 cached), vet 63.7s wall/45.8s cpu (215/1324 cached), test 35.7s wall/21.4s cpu (0/53 cached), link 33.5s wall/21.9s cpu (0/53 cached); likely cause: compile phase dominates (71%)
- helm/helm pr-warm: ratio 1.09 (go 47.9s, vxtest 52.0s)
    - vxtbench-r1-helm__helm vxtest phases: link 155.1s wall/86.4s cpu (1/41 cached), test 87.9s wall/31.9s cpu (0/41 cached), compile 48.1s wall/29.0s cpu (3313/3439 cached), vet 15.7s wall/7.4s cpu (3298/3379 cached); likely cause: link phase dominates (51%)
    - vxtbench-r2-helm__helm vxtest phases: link 128.2s wall/73.6s cpu (1/41 cached), test 75.6s wall/25.1s cpu (0/41 cached), compile 39.2s wall/22.5s cpu (3311/3439 cached), vet 11.8s wall/5.4s cpu (3298/3379 cached); likely cause: link phase dominates (50%)
    - vxtbench-r3-helm__helm vxtest phases: link 149.0s wall/84.7s cpu (1/41 cached), test 98.1s wall/33.6s cpu (0/41 cached), compile 51.3s wall/30.3s cpu (3311/3439 cached), vet 16.6s wall/7.5s cpu (3298/3379 cached); likely cause: link phase dominates (47%)
- gohugoio/hugo pr-cold: ratio 1.08 (go 1163.7s, vxtest 1260.3s)
    - vxtbench-r1-gohugoio__hugo vxtest phases: compile 4284.1s wall/2948.1s cpu (758/4894 cached), vet 396.5s wall/183.7s cpu (887/4742 cached), link 286.2s wall/149.8s cpu (0/145 cached), test 209.1s wall/123.0s cpu (0/145 cached); likely cause: compile phase dominates (83%)
    - vxtbench-r2-gohugoio__hugo vxtest phases: compile 6114.4s wall/4218.3s cpu (739/4894 cached), vet 591.8s wall/274.3s cpu (832/4742 cached), link 366.4s wall/196.0s cpu (0/145 cached), test 284.4s wall/173.6s cpu (0/145 cached); likely cause: compile phase dominates (83%)
    - vxtbench-r3-gohugoio__hugo vxtest phases: compile 6548.3s wall/4495.1s cpu (784/4894 cached), vet 630.1s wall/294.6s cpu (839/4742 cached), link 391.5s wall/215.4s cpu (0/145 cached), test 301.1s wall/184.4s cpu (0/145 cached); likely cause: compile phase dominates (83%)
- gohugoio/hugo full-cold: ratio 1.08 (go 1153.2s, vxtest 1245.4s)
    - vxtbench-r1-gohugoio__hugo vxtest phases: compile 4251.8s wall/2941.2s cpu (815/4894 cached), vet 393.0s wall/183.6s cpu (895/4742 cached), link 283.3s wall/148.8s cpu (0/145 cached), test 178.5s wall/117.9s cpu (0/145 cached); likely cause: compile phase dominates (83%)
    - vxtbench-r2-gohugoio__hugo vxtest phases: compile 6096.1s wall/4177.2s cpu (781/4894 cached), vet 574.1s wall/270.4s cpu (835/4742 cached), link 360.7s wall/191.8s cpu (0/145 cached), test 254.1s wall/174.5s cpu (0/145 cached); likely cause: compile phase dominates (84%)
    - vxtbench-r3-gohugoio__hugo vxtest phases: compile 6639.2s wall/4563.6s cpu (783/4894 cached), vet 637.1s wall/299.0s cpu (841/4742 cached), link 397.5s wall/218.8s cpu (0/145 cached), test 261.6s wall/180.0s cpu (0/145 cached); likely cause: compile phase dominates (84%)
- syncthing/syncthing pr-warm: ratio 1.07 (go 40.3s, vxtest 43.2s)
    - vxtbench-r1-syncthing__syncthing vxtest phases: test 43.8s wall/18.7s cpu (1/9 cached), compile 13.4s wall/15.9s cpu (4203/4229 cached), link 12.2s wall/6.3s cpu (16/21 cached), vet 3.3s wall/1.3s cpu (4109/4117 cached); likely cause: test phase dominates (60%)
    - vxtbench-r2-syncthing__syncthing vxtest phases: test 41.8s wall/17.6s cpu (1/9 cached), compile 12.5s wall/15.5s cpu (4203/4229 cached), link 12.4s wall/6.3s cpu (16/21 cached), vet 3.2s wall/1.3s cpu (4109/4117 cached); likely cause: test phase dominates (60%)
    - vxtbench-r3-syncthing__syncthing vxtest phases: test 42.4s wall/18.8s cpu (1/9 cached), link 13.9s wall/6.3s cpu (16/21 cached), compile 12.7s wall/15.9s cpu (4203/4229 cached), vet 3.7s wall/1.3s cpu (4109/4117 cached); likely cause: test phase dominates (58%)
- gohugoio/hugo pr-warm: ratio 1.07 (go 1019.3s, vxtest 1087.4s)
    - vxtbench-r1-gohugoio__hugo vxtest phases: compile 3221.6s wall/2515.7s cpu (2849/4828 cached), link 252.0s wall/141.7s cpu (0/115 cached), test 250.6s wall/123.5s cpu (0/115 cached), vet 200.5s wall/118.3s cpu (2842/4706 cached); likely cause: compile phase dominates (82%)
    - vxtbench-r2-gohugoio__hugo vxtest phases: compile 4655.8s wall/3659.6s cpu (2846/4828 cached), link 364.1s wall/191.5s cpu (0/115 cached), test 356.9s wall/181.2s cpu (0/115 cached), vet 303.1s wall/178.1s cpu (2838/4706 cached); likely cause: compile phase dominates (82%)
    - vxtbench-r3-gohugoio__hugo vxtest phases: compile 4847.1s wall/3772.4s cpu (2852/4828 cached), test 384.2s wall/189.6s cpu (0/115 cached), link 358.5s wall/202.5s cpu (0/115 cached), vet 317.2s wall/183.2s cpu (2837/4706 cached); likely cause: compile phase dominates (82%)
- go-playground/validator full-cold: ratio 1.05 (go 20.7s, vxtest 21.8s)
    - vxtbench-r1-go-playground__validator vxtest phases: compile 51.1s wall/54.1s cpu (0/259 cached), link 11.5s wall/9.5s cpu (0/26 cached), vet 10.9s wall/8.9s cpu (1/222 cached), test 0.6s wall/0.3s cpu (0/26 cached); likely cause: compile phase dominates (69%)
    - vxtbench-r2-go-playground__validator vxtest phases: compile 46.3s wall/50.6s cpu (0/259 cached), link 10.1s wall/8.5s cpu (0/26 cached), vet 9.9s wall/8.3s cpu (1/222 cached), test 0.5s wall/0.3s cpu (0/26 cached); likely cause: compile phase dominates (69%)
    - vxtbench-r3-go-playground__validator vxtest phases: compile 50.6s wall/52.3s cpu (0/259 cached), link 11.1s wall/9.1s cpu (0/26 cached), vet 10.6s wall/8.7s cpu (1/222 cached), test 0.6s wall/0.3s cpu (0/26 cached); likely cause: compile phase dominates (69%)

## Parity differences

- TheAlgorithms/Go pr-warm rep 2: failing packages among the selected differ: only go [], only vxtest ['github.com/TheAlgorithms/Go/cipher/transposition'] | github.com/TheAlgorithms/Go/cipher/transposition: package pass (go) vs fail (vxtest)
- beego/beego pr-warm rep 3: failing packages among the selected differ: only go [], only vxtest ['github.com/beego/beego/v2/core/logs'] | github.com/beego/beego/v2/core/logs: package pass (go) vs fail (vxtest)
- fatedier/frp full-cold rep 3: failing packages differ: only go ['github.com/fatedier/frp/server'], only vxtest [] | github.com/fatedier/frp/server: package fail (go) vs pass (vxtest)
- helm/helm full-cold rep 3: failing packages differ: only go [], only vxtest ['helm.sh/helm/v4/pkg/registry'] | helm.sh/helm/v4/pkg/registry: package pass (go) vs fail (vxtest)
- helm/helm pr-cold rep 2: failing packages among the selected differ: only go ['helm.sh/helm/v4/pkg/registry'], only vxtest [] | helm.sh/helm/v4/pkg/registry: package fail (go) vs pass (vxtest)
- helm/helm pr-warm rep 3: helm.sh/helm/v4/pkg/registry.TestRegistryScopeTestSuite/Test_2_Check_Pull_Request_Scope: pass (go) vs fail (vxtest)
- syncthing/syncthing full-cold rep 1: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing full-cold rep 2: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing full-cold rep 3: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-cold rep 1: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-cold rep 2: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-cold rep 3: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-warm rep 1: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-warm rep 2: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing pr-warm rep 3: failing packages among the selected differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing rerun rep 1: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing rerun rep 2: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- syncthing/syncthing rerun rep 3: failing packages differ: only go ['github.com/syncthing/syncthing/cmd/syncthing/generate'], only vxtest [] | github.com/syncthing/syncthing/cmd/syncthing/generate: package fail (go) vs skip (vxtest)
- zeromicro/go-zero full-cold rep 2: exit class ok (go) vs fail (vxtest) | failing packages differ: only go [], only vxtest ['github.com/zeromicro/go-zero/core/queue'] | github.com/zeromicro/go-zero/core/queue: package pass (go) vs fail (vxtest)
- zeromicro/go-zero pr-cold rep 1: failing packages among the selected differ: only go ['github.com/zeromicro/go-zero/core/stores/redis'], only vxtest [] | github.com/zeromicro/go-zero/core/stores/redis: package fail (go) vs pass (vxtest)
- zeromicro/go-zero pr-cold rep 2: failing packages among the selected differ: only go [], only vxtest ['github.com/zeromicro/go-zero/core/stores/redis'] | github.com/zeromicro/go-zero/core/stores/redis: package pass (go) vs fail (vxtest)
- zeromicro/go-zero pr-cold rep 3: failing packages among the selected differ: only go [], only vxtest ['github.com/zeromicro/go-zero/core/stores/redis'] | github.com/zeromicro/go-zero/core/stores/redis: package pass (go) vs fail (vxtest)

## Not measured

None.
