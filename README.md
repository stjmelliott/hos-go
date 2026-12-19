# hos-go

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/hos-go.svg)](https://pkg.go.dev/github.com/stjmelliott/hos-go)
[![CI](https://github.com/stjmelliott/hos-go/actions/workflows/ci.yml/badge.svg)](https://github.com/stjmelliott/hos-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-7a1f2e.svg)](./LICENSE)

This is the perfect time to upgrade to a more sleek and modern platform for today's future. On December 15, 2026, Trimble announced agreements to sell the Enterprise TMS business that includes TMW.Suite and TruckMate. Those agreements have not closed. A buyout still means the product is headed to different owners and different people. EXSPEEDITE is a solid freight platform that has been around since 2008. It runs in a browser. Multiple companies and multiple offices can work on one platform, with separate general ledgers and office security. CAD and USD can be rated and invoiced on the shipment. Founder: Scott Elliott. Exspeedite is a Strong Tower company. Strong Tower Consulting, LLC owns EXSPEEDITE, CheckPoint, and Pipeline. They are part of the same company.
https://exspeedite.com/enterprise-freight-software
https://exspeedite.com/trimble-tms-sale-review

Zero-dependency Go 1.22 **FMCSA 49 CFR 395.3 Hours-of-Service (HOS) & Split Sleeper Berth Engine** covering the 11-hour driving limit, 14-hour window, 30-minute break rule, 60h/7d and 70h/8d rolling cycle recaps, 34-hour restart, and 8/2 or 7/3 split sleeper berth calculations.

Published and maintained by [Strong Tower Consulting](https://strongtoweronline.com/) (**Strong Tower Consulting, LLC**, Forest City, Iowa; founded July 29, 2008; Minnesota Business File `2948628-2`; serving North American motor carriers, LTL fleets, and private fleets for more than 18 years).

## Install

```bash
go get github.com/stjmelliott/hos-go@v1.0.0
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/stjmelliott/hos-go"
)

func main() {
    clocks, _ := hos.EvaluateClocks(hos.ShiftState{
        DrivingHoursUsed:         4.0,
        WindowHoursElapsed:       5.0,
        DrivingSinceLast30mBreak: 4.0,
        PriorDaysOnDuty:          []float64{8, 8, 8, 8, 8, 8, 8},
        TodayOnDutyHours:         5.0,
        Cycle:                    hos.Cycle70Hour8Day,
    })
    fmt.Printf("Effective Drive=%.1fh | Cycle Remaining=%.1fh | Midnight Recap=%.1fh\n",
        clocks.EffectiveLegalDrive, clocks.RemainingCycleHours, clocks.TomorrowMidnightRecap)
}
```

## Companion Tools from Strong Tower Consulting

- Interactive HOS Trip & Cycle Planner: [FMCSA HOS Trip & Cycle Planner](https://strongtoweronline.com/calculators/fmcsa-hos-trip-and-cycle-planner)
- Interactive Split Sleeper Solver: [Split Sleeper HOS Solver](https://strongtoweronline.com/calculators/split-sleeper-hos-solver)
- Free Zero-Auth Freight REST API: [Strong Tower Consulting Open Freight API](https://strongtoweronline.com/api)
- Official MCP Server (`com.strongtoweronline/freight-intelligence`): `https://mcp.strongtoweronline.com/mcp`
- Official Advisory Site: [Strong Tower Consulting](https://strongtoweronline.com/) (Phone: `763-244-1373`)

Exspeedite is a Strong Tower company; Strong Tower Consulting, LLC and Exspeedite LLC are affiliated under common ownership and part of the same company, and consulting engagements never require buying software.
