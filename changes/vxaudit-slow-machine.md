---
section: Fixed
---

## en

- `vxaudit -mutate` no longer counts a survivor as detected because the machine got slow. A mutant whose tests take longer than the limit was `timed_out`, which the score counts like a kill, so on a busy machine the score went up to 100 % and `-fail-under` passed. Now the same tests run once without the mutant after a timeout. If they are slow too, the mutant gets a longer limit and one more run; if it still times out, the report says that the machine was slow. If they fail or time out, the mutant is `unverified` and the gate does not pass. The README named other defaults than the program has: `-min-timeout` is 500ms and `-timeout-factor` is 10.

## pt-br

- O `vxaudit -mutate` não conta mais um sobrevivente como detectado só porque a máquina ficou lenta. Um mutante cujos testes passavam do limite saía como `timed_out`, que vale na nota o mesmo que um mutante morto; numa máquina ocupada a nota subia até 100 % e o `-fail-under` passava. Agora, depois de um timeout, os mesmos testes rodam uma vez sem o mutante. Se também estiverem lentos, o mutante ganha um limite maior e mais uma rodada; se ainda assim passar do limite, o relatório diz que a máquina estava lenta. Se falharem ou passarem do limite, o mutante fica `unverified` e o gate não passa. O README citava padrões diferentes dos do programa: `-min-timeout` é 500ms e `-timeout-factor` é 10.
