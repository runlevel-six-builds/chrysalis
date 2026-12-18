# ADR-0002: An optional done checkbox on collapsed cards

- **Status:** Accepted
- **Date:** 2026-11-20

## Context

DESIGN.md §3.2 is a decided item: collapsed cards show the title only, and anything extra (label dots, the due date,
checklist progress) is a per-board toggle that is off by default. That keeps a board calm to look at (§3.6).

Cards can already be marked done, with an undo toast, the completion flutter and the option to hide completed cards.
But the only way to do it was the **Mark done** button on an expanded card, so finishing a card took two or three
clicks: expand, mark done, collapse again. The app's primary user asked to complete cards without expanding them, for
boards that are used as checklists of small tasks.

## Decision

Add a per-board display setting, **Done checkbox** (`showDoneCheckbox`), next to the other collapsed-card toggles in
board settings. When it's on, every card, collapsed or expanded, shows a native checkbox in its title row, between the
chevron and the title. Checking or unchecking it does exactly what **Mark done** and **Mark not done** do, so undo,
the flutter and hiding completed cards all behave the same. When the checkbox shows, the ✓ before a done card's title
is hidden, so done isn't shown twice.

Like the other extras, the setting is **off by default**, for new and existing boards, so the default board stays as
calm as §3.2 describes. Settings are stored as JSON, so a missing value reads as off and no migration is needed.

For the keyboard, `D` on a focused card toggles done whether or not the checkbox shows; the expanded card's **Mark
done** button is its visible equivalent.

The maintainer approved this departure from §3.2, which now lists the toggle and links here.

## Consequences

- Boards used as task lists can be worked through in one click per card, without expanding anything.
- A collapsed card can now hold a second inline control besides the chevron and the open button. The checkbox is kept
  out of the tab order, like those, and clicking it never expands the card, starts a drag or opens the full view.
- If more requests come for controls on collapsed cards, each should be weighed against the calm default the same
  way: as an off-by-default per-board toggle, or not at all.
