---
section: Changed
---

## en

- The native object cache renews an entry when it is reused and trims itself as go trims its build cache: at most once a day it drops entries unused for five days and temporary files older than an hour, so it no longer grows without bound. Refs #1578, #1537.

## pt-br

- O cache de objetos nativo renova uma entrada quando ela é reaproveitada e se apara como o go apara seu cache de build: no máximo uma vez por dia descarta entradas sem uso há cinco dias e arquivos temporários com mais de uma hora, então não cresce mais sem limite. Refs #1578, #1537.
