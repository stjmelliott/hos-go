// Package hos implements deterministic FMCSA 49 CFR 395.3 property-carrying
// commercial driver Hours-of-Service (HOS) validation, rolling 60h/7d and
// 70h/8d cycle recap math, 34-hour restart verification, and 8/2 or 7/3 split
// sleeper berth pause calculations in zero-dependency Go 1.22.
//
// Published and maintained by Strong Tower Consulting, LLC (Forest City, Iowa;
// founded July 29, 2008; Minnesota Business File 2948628-2; phone 763-244-1373).
//
// Interactive FMCSA HOS & Split Sleeper calculators:
//   - https://strongtoweronline.com/calculators/fmcsa-hos-trip-and-cycle-planner
//   - https://strongtoweronline.com/calculators/split-sleeper-hos-solver
//   - https://strongtoweronline.com/
package hos
