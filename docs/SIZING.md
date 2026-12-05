# How big a spec may be

> **Provisional (2026-12-05).** This is our current best guess, not a settled rule. We haven't yet
> checked it against real specs or real agent runs, and the approach may change: the measure, the
> default, or whether Roux should limit size at all. Gumbo's cost-per-spec data is meant to settle it.

Roux limits spec size to fight review fatigue. Counting requirements is a weak way to do it, for
the same reason lines of code are a weak measure of productivity: "show a toast" and "sync across
devices" each count as one requirement. So Roux limits what a person has to review, using
published inspection rates. It leaves build cost to the tool that can measure it.

These are defaults. Every project can change them (see [Changing the limits](#changing-the-limits)).

## Review cost: words a person must check

**Default: at most 540 words in the Requirements section** (`review_words`), about one hour of
careful reading.

- Gilb and Graham's *Software Inspection* (1993) puts the best checking rate for documents at
  1 ± 0.8 pages an hour, where a page is about 300 words ([survey][survey]). The fast end of that
  range is 1.8 pages, or 540 words, an hour.
- SmartBear's study of review at Cisco found defect finding falls off in long sessions and
  recommends reviewing for no more than 60 to 90 minutes at a time ([SmartBear][smartbear]).
- Together: a spec's binding text should fit one review sitting of an hour at a careful pace.

Only the Requirements section counts. It's the contract; scenarios illustrate it, and `roux check`
already verifies that every requirement is covered. If your reviewers check scenarios line by
line too, lower the limit.

**How solid this is:** the inspection-rate figures are old and were measured mostly on code and
design documents read by people. NASA's re-check of its own page-rate guidelines found the benefit
[didn't hold across all its data][nasa], and the SmartBear figures come from a vendor. Treat 540
as a defensible starting point, not a law.

## Optional: a requirement count

`requirements` caps the number of requirements, and is off by default. A project might want it
because models follow many simultaneous instructions less reliably as the number grows, and favour
the earliest ones ([IFScale][ifscale]). That study measured simple instructions at counts far above
a typical spec, so it doesn't by itself justify any particular number.

## Build cost belongs to the runner, not the spec

For a person coding by hand, a spec's size predicts the hours it takes. For coding agents, what
limits the work is **wall time** (how long a run takes) and **usage** (how much of a
subscription's 5-hour and weekly allowance it uses up).

- METR measures the length of task, in human expert time, that a model completes at a given
  success rate. Success falls as tasks get longer: the horizon at 80% success is about 5× shorter
  than at 50% ([METR][metr]). Big specs don't only cost more to build; they also fail more often.
- An agent's wall time and usage don't follow from a spec's text, so Roux doesn't estimate them.
  Gumbo measures them for every run (duration, turns, tokens, budget before and after) in its run
  records. A team can compare those records with its specs and tune its limits to what its agents
  actually finish within one run and one allowance window.

Gumbo takes a spec as a file and never parses it, so a project can use Roux's format, its own
format, or none.

## Splitting a spec that's too big

Split into thin end-to-end slices, not layers. Mike Cohn's SPIDR names five ways
([Mountain Goat Software][spidr]):

- **Spike:** pull research out into its own task.
- **Path:** split by workflow path.
- **Interface:** split by interface.
- **Data:** split by kind of data.
- **Rule:** split by business rule.

The "Small" in INVEST is the same idea for user stories.

## Changing the limits

Set project-wide limits in `roux.yaml` at the project root:

```yaml
limits:
  review_words: 800   # 0 turns a limit off
  requirements: 20
```

A spec can override them in its own header with `limits: {review_words: 300}`. Overrides are
visible in review, which is the point: raising a limit should be a decision, not an accident.

## Sources

- METR, *Measuring AI Ability to Complete Long Tasks* (2025): [arXiv 2503.14499][metr], with live
  results at [metr.org/time-horizons](https://metr.org/time-horizons/).
- Gilb and Graham, *Software Inspection* (1993), via Wagner, *A literature survey of the quality
  economics of defect-detection techniques*: [arXiv 1612.04590][survey].
- NASA, a review of its software inspection guidelines: [NTRS 20090004415][nasa].
- SmartBear, *Best practices for peer code review*: [smartbear.com][smartbear].
- Jaroslawicz et al., *How Many Instructions Can LLMs Follow at Once?* (2025): [arXiv 2507.11538][ifscale].
- Cohn, *SPIDR: five simple but powerful ways to split user stories*: [mountaingoatsoftware.com][spidr].

[metr]: https://arxiv.org/abs/2503.14499
[survey]: https://arxiv.org/abs/1612.04590
[nasa]: https://ntrs.nasa.gov/citations/20090004415
[smartbear]: https://smartbear.com/learn/code-review/best-practices-for-peer-code-review/
[ifscale]: https://arxiv.org/abs/2507.11538
[spidr]: https://www.mountaingoatsoftware.com/blog/five-simple-but-powerful-ways-to-split-user-stories
