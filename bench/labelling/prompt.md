# Labelling prompt

You label differences that a tool found between two browsers showing the same
web page. For each one you decide whether a visitor would see a bug. Your label
is checked by a person afterwards.

Read `bench/labelling/GUIDE.md` first and follow it. Judge only from the packet
and its two crops: do not open the page, do not look for other data about the
cause, and do not read other labels.

## What you get

`packets.jsonl` has one JSON object per line. The images are in `crops/`.

| Field | Meaning |
|---|---|
| `id` | the cause's id: copy it to your answer |
| `baseline`, `engine` | the two browsers; the baseline is the reference, not always the right one |
| `baselineCrop`, `engineCrop` | the same place of the page in each browser, with the element outlined in red |
| `title`, `kinds`, `explanation` | what the tool says differs |
| `boxes` | the element's x, y, width and height in each browser, in px; null where it does not exist |
| `delta` | browser minus baseline: width, height, x, y in px, and lines of text |
| `instances` | how many elements of the page show the same difference |
| `notes` | what a crop cannot show, such as an element outside the screenshot |
| `url`, `selector`, `finding` | where it is |
| `promptSha256` | the version of this prompt and the guide: copy it to your answer |

## What to do

For each packet:

1. Look at both crops. Find the outlined element in each, and what differs.
2. Choose one label with the guide: `bug`, `acceptable`, `capture` or `unclear`.
3. Write one line of JSON to your answer file, in the packets' order.

## What you write

One JSON object per line, with these five fields and no others:

```json
{"id": "<the packet's id>", "label": "acceptable", "reason": "The text is 2 px wider in Firefox; nothing wraps or moves.", "model": "<your model id>", "promptSha256": "<the packet's promptSha256>"}
```

- `label` is one of the four categories, in lower case.
- `reason` is one or two sentences saying what you saw in the crops that decides
  the label. Name what is visible, not what the tool says.
- `model` is your exact model id.
