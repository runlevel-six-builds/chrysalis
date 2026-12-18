// Copyright 2026 Jason Hall
// SPDX-License-Identifier: Apache-2.0

// A board's icon: its emoji, or its uploaded image at the emoji's size.

import { useSyncExternalStore } from "react";

import { attachmentUrl, type Board } from "../api";

// applyAppearance keeps the root's "reduce-motion" class in step with the
// app's motion setting and the system's prefers-reduced-motion.
const subscribe = (onChange: () => void) => {
  const obs = new MutationObserver(onChange);
  obs.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
  return () => obs.disconnect();
};
const reduced = () =>
  document.documentElement.classList.contains("reduce-motion") ||
  (!document.documentElement.classList.contains("motion-set") &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches);

/** Whether motion is reduced, by the app's setting or the system's. */
export const useReducedMotion = () => useSyncExternalStore(subscribe, reduced, () => false);

/** The image icon's URL: its still thumbnail (an animated GIF's first frame) when motion is reduced. */
export const boardIconUrl = (id: string, still: boolean) => attachmentUrl(id, still);

/**
 * Shows a board's icon, or nothing when it has none. Decorative: the board's
 * name always sits next to it. `after` follows the icon inside its span
 * (such as a space before the name).
 */
export function BoardIcon({
  board,
  className,
  after,
}: {
  board: Pick<Board, "icon" | "iconImage">;
  className?: string;
  after?: string;
}) {
  const still = useReducedMotion();
  if (board.iconImage) {
    return (
      <span className={className} aria-hidden="true">
        <img className="board-icon-img" src={boardIconUrl(board.iconImage, still)} alt="" />
        {after}
      </span>
    );
  }
  if (!board.icon) return null;
  return (
    <span className={className} aria-hidden="true">
      {board.icon}
      {after}
    </span>
  );
}
