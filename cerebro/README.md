## Project: "Cerebro"

### Generated with
 - Types for the network messaging: false
 - Enabled Observer (http://localhost:9911): false

### Supervision Tree

Applications
 - `App{}` cerebro/apps/app/app.go
   - `Sup{}` cerebro/apps/app/sup.go
     - `TcpReceiver{}` cerebro/apps/app/tcpreceiver.go
     - `Api{}` cerebro/apps/app/api.go
     - `ResultsWatcher{}` cerebro/apps/app/resultswatcher.go


#### Used command

This project has been generated with the `ergo` tool. To install this tool, use the following command:

`$ go install ergo.services/tools/ergo@latest`

Below the command that was used to generate this project:

```$ ergo -init Cerebro -with-app App -with-sup App:Sup -with-tcp Sup:TcpReceiver -with-web Sup:Api -with-actor Sup:ResultsWatcher ```
