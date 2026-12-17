import type React from 'react';

export function runThemeTransition(
  eventOrRect: React.MouseEvent | { clientX: number; clientY: number } | undefined,
  applyDomAndState: () => void,
) {
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const docAny = document as unknown as {
    startViewTransition?: (cb: () => void) => { finished: Promise<void> };
  };

  let x = window.innerWidth / 2;
  let y = window.innerHeight / 2;
  if (eventOrRect && typeof eventOrRect.clientX === 'number' && eventOrRect.clientX > 0) {
    x = eventOrRect.clientX;
    y = eventOrRect.clientY;
  }

  const endRadius = Math.hypot(
    Math.max(x, window.innerWidth - x),
    Math.max(y, window.innerHeight - y),
  );

  document.documentElement.style.setProperty('--theme-vt-x', `${x}px`);
  document.documentElement.style.setProperty('--theme-vt-y', `${y}px`);
  document.documentElement.style.setProperty('--theme-vt-r', `${Math.ceil(endRadius)}px`);

  if (!prefersReduced && typeof docAny.startViewTransition === 'function') {
    docAny.startViewTransition(() => {
      applyDomAndState();
    });
  } else {
    applyDomAndState();
  }
}
