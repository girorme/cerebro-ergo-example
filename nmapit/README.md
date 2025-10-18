## Project: "Nmapit"

### Generated with
 - Types for the network messaging: false
 - Enabled Observer (http://localhost:9911): false

### Supervision Tree

Applications
 - `App{}` nmapit/apps/app/app.go
   - `Sup{}` nmapit/apps/app/sup.go
     - `Pool{}` nmapit/apps/app/pool.go


#### Used command

This project has been generated with the `ergo` tool. To install this tool, use the following command:

`$ go install ergo.services/tools/ergo@latest`

Below the command that was used to generate this project:

```$ ergo -init Nmapit -with-app App -with-sup App:Sup -with-pool Sup:Pool ```
