# Design

## Context

Report causes on the benchmark's development half (118 sites, run 1), after the prototype of `use-compared-run-evidence` left 926 of the first 985 and added 4. Each cause is counted once, in this order:

| Signal | No hard consequence | Hard consequence | Labelled, no hard consequence |
|---|---|---|---|
| The same drawing, more than 3 px higher or lower | 35 | 0 | 2 `capture` |
| Other text in the element | 73 | 41 | 8 `capture`, 1 `acceptable` |
| Hidden in both | 24 | 1 | 3 `acceptable`, 1 `capture` |
| Outside the page's canvas, or without area, in both | 30 | 38 | 3 `acceptable` |
| Below the picture's 16,000 px limit | 20 | 20 | 1 `acceptable`, 1 `unclear` |

The first four rows without a hard consequence are 162 causes. No labelled `bug` is among them, but the half has only 6. These counts come from a script that reads the captures; the rules below are stricter in places, so they will move somewhat fewer.

The labels were read to understand the false alarms. No threshold may come from them (`specs/SPEC-ground-truth.md` § 4c).

## Goals / Non-Goals

**Goals:**
- Report holds no cause that its own evidence shows not to be a layout difference.

**Non-Goals:**
- Moving causes with a hard consequence, although 80 of them have one of these signals.
- Pages that were served in another version, and other pictures or links inside an element: one labelled `bug` had that signal.
- Taking a capture again when its page moved. That changes the capture.

## Decisions

### 1. Different text: compare what the element says, not how it is drawn

The capture has a hash of each element's text as written in the page, which styles and line breaks do not change. A cause is about content when the visible texts inside its element, taken as a collection without order, differ between the engines. An element present in one engine only has a hard consequence and is not touched.

*Alternative:* leave such elements out of the comparison, as for content that changes by itself. The reader would not learn that the page differs.

### 2. Not visible: hidden, outside the canvas, or without area, in both engines

If either engine shows it, the cause stays.

### 3. Displaced picture: only when the surroundings moved by the same amount

A drawing found higher or lower is not enough: a background placed 10 px too low is a real bug and looks the same. The rule asks that the text elements around it, which layout says did not move, are displaced by the same amount in the picture. On dpbossx.net all of the page below 1,668 px sits 50 px lower in Chrome's picture. The count above was made without this condition.

The search radius and the number of neighbours come from the planted suite and pages displaced on purpose, not from the labels.

### 4. The reason is written in the cause

The cause's title ends with the reason, in parentheses, so a reader who disagrees can see why. No schema change. The plan said the note, but a cause's note stays inside the program: neither `findings.json` nor the report has it. Causes with a reason are grouped apart, so that a title never speaks for an element it is not true of.

### 5. Measured before it is decided

Task 1.1 applies the rules to the kept mutation runs and gives the injected bugs that would leave Report. The proposed limit is 0.5 points of recall per engine, as the last rule of this kind cost 0.2 to 0.3. The owner sets it.

### 6. What the measurement gave (task 1.1, 2026-12-28)

Injected bugs: the effective mutants of the development half in both kept runs, judged on the findings stored with them. A bug is lost when every Report cause that found it would move to Info. Natural causes: the 930 Report causes of the clean pages of run 1 (460 in Firefox, 470 in WebKitGTK). Causes with a hard consequence never move.

| Rule | Causes moved, Firefox + WebKitGTK | Bugs lost in Firefox (1,634 found of 2,264) | Bugs lost in WebKitGTK (1,546 found of 2,201) |
|---|---|---|---|
| Different text, as decision 1 has it | 31 + 40 = 71 | 14 (0.62 points) | 25 (1.14) |
| Different text, only when each side shows text the other does not have at all | 30 + 34 = 64 | 11 (0.49) | 12 (0.55) |
| Hidden in both | 9 + 8 = 17 | 3 (0.13) | 2 (0.09) |
| Outside the canvas in both | 18 + 15 = 33 | 58 (2.56) | 60 (2.73) |
| Without area in both | 0 | 0 | 0 |
| The second and the third row together | 39 + 42 = 81 | 14 (0.62) | 14 (0.64) |

- As planned, the text and visibility rules together move 118 causes and lose 3.1 and 3.7 points, far over the proposed 0.5.
- The cost is in the elements outside the canvas. The bugs were injected there on purpose or by chance, and such an element can come into view later (the next slide of a carousel, for example).
- Proposed to the owner: the second and the third row, with a limit of 0.7 points per engine; leave out the canvas and area conditions.
- **Approved by the owner on 2026-12-28:** exactly that. Decisions 1 and 2 are narrowed accordingly.
- The displaced picture (decision 3) is not in the table: it needs the pictures, and is measured with the product's code in task 3.1.
- The stored findings are from before `use-compared-run-evidence`.

## Risks / Trade-offs

- [A real bug on an element whose text also differs] → It stays in Info and in the next capture, if the text then agrees, in Report. The injected bugs do not change text, so task 1.1 cannot measure this one; the specification of the rule is narrow for that reason.
- [A menu that is hidden in both engines is broken when opened] → Omnisnap does not open it today either.
- [The search for a displaced picture is slow] → It runs only for elements already found to be drawn differently. Task 2.3 measures it.
