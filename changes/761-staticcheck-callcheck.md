---
section: Changed
---

## en

- Twelve of staticcheck's call checks, SA1000, SA1002, SA1003, SA1007, SA1010, SA1011, SA1014, SA1020, SA1024, SA1030, SA5009 and SA6000, are ported as vxc code onto vxc's copy of staticcheck's IR, with the same findings. Upstream walks every call of every function once per check; the port collects the calls to the functions these checks have rules for in one pass and hands each check its own. They wait for the IR flip, so by default they still run hosted and nothing changes.

## pt-br

- Doze checks de chamada do staticcheck, SA1000, SA1002, SA1003, SA1007, SA1010, SA1011, SA1014, SA1020, SA1024, SA1030, SA5009 e SA6000, são portados como código do vxc sobre a cópia da IR do staticcheck no vxc, com os mesmos achados. O upstream percorre toda chamada de toda função uma vez por check; a porta coleta numa só passada as chamadas às funções para as quais esses checks têm regras e entrega a cada check as suas. Eles esperam a virada da IR, então por padrão ainda rodam hospedados e nada muda.
