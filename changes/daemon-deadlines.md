---
section: Fixed
---

## en

- A typed daemon that stops answering no longer blocks the client: the client gives up after 30 seconds without a heartbeat and runs the analysis in-process with a warning. A busy daemon writes a heartbeat every 2 seconds and is never timed out, however long its analysis takes. The stop request has a 5-second bound, and a daemon cancels an analysis as soon as its client disconnects.

## pt-br

- Um daemon tipado que para de responder não trava mais o cliente: o cliente desiste após 30 segundos sem um heartbeat e roda a análise no próprio processo com um aviso. Um daemon ocupado envia um heartbeat a cada 2 segundos e nunca é cortado por tempo, não importa quanto dure a análise. O pedido de parada tem um limite de 5 segundos, e o daemon cancela a análise assim que o cliente se desconecta.
