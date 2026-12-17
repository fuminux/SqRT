import React, { useEffect, useRef } from 'react';
import type { ColorThemeId } from '../types';

interface ThemeEffectsProps {
  colorTheme: ColorThemeId;
  mode: 'dark' | 'light';
  disabled: boolean;
}

export const ThemeEffects: React.FC<ThemeEffectsProps> = ({ colorTheme, mode, disabled }) => {
  const amberRef = useRef<HTMLCanvasElement>(null);
  const sakuraRef = useRef<HTMLCanvasElement>(null);
  const snowRef = useRef<HTMLCanvasElement>(null);
  const bloodyRef = useRef<HTMLCanvasElement>(null);
  const radiationRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const syncSize = () => {
      [
        amberRef.current,
        sakuraRef.current,
        snowRef.current,
        bloodyRef.current,
        radiationRef.current,
      ].forEach((c) => {
        if (c) {
          c.width = window.innerWidth;
          c.height = window.innerHeight;
        }
      });
    };
    syncSize();
    window.addEventListener('resize', syncSize);
    return () => window.removeEventListener('resize', syncSize);
  }, []);

  useEffect(() => {
    if (disabled || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      return;
    }

    let rafId = 0;

    if (colorTheme === 'amber' && amberRef.current) {
      const canvas = amberRef.current;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;

      const palette =
        mode === 'light'
          ? ['#C67400', '#B85414', '#D48A10', '#A34317', '#8F630A']
          : ['#F5BC48', '#E08E26', '#D46A28', '#F2A33C', '#C97B2A'];

      const leaves = Array.from({ length: 26 }, (_, i) => ({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        size: 6 + Math.random() * 5.5,
        vy: 0.65 + Math.random() * 0.95,
        vx: -0.25 + Math.random() * 0.7,
        rot: Math.random() * Math.PI * 2,
        vrot: (Math.random() - 0.5) * 0.024,
        tilt: Math.random() * Math.PI * 2,
        vtilt: 0.02 + Math.random() * 0.025,
        swayPhase: Math.random() * Math.PI * 2,
        color: palette[i % palette.length],
        alpha: 0.48 + Math.random() * 0.36,
      }));

      const drawLeaf = (
        x: number,
        y: number,
        size: number,
        rot: number,
        tilt: number,
        color: string,
        alpha: number,
      ) => {
        ctx.save();
        ctx.translate(x, y);
        ctx.rotate(rot);
        ctx.scale(Math.max(0.28, Math.abs(Math.cos(tilt))), 1);
        ctx.globalAlpha = alpha;
        ctx.fillStyle = color;

        // Autumn leaf silhouette
        ctx.beginPath();
        ctx.moveTo(0, -size);
        ctx.bezierCurveTo(size * 0.78, -size * 0.55, size * 0.85, size * 0.35, 0, size * 0.85);
        ctx.bezierCurveTo(-size * 0.85, size * 0.35, -size * 0.78, -size * 0.55, 0, -size);
        ctx.fill();

        // Stem & subtle central vein
        ctx.strokeStyle = 'rgba(0, 0, 0, 0.24)';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(0, -size * 0.72);
        ctx.lineTo(0, size * 1.18);
        ctx.stroke();

        ctx.restore();
      };

      const frame = () => {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        for (const l of leaves) {
          l.swayPhase += 0.02;
          l.x += l.vx + Math.sin(l.swayPhase) * 0.55;
          l.y += l.vy;
          l.rot += l.vrot;
          l.tilt += l.vtilt;

          if (l.y > canvas.height + 18) {
            l.y = -18;
            l.x = Math.random() * canvas.width;
          }
          if (l.x > canvas.width + 18) l.x = -18;
          if (l.x < -18) l.x = canvas.width + 18;

          drawLeaf(l.x, l.y, l.size, l.rot, l.tilt, l.color, l.alpha);
        }
        rafId = requestAnimationFrame(frame);
      };
      rafId = requestAnimationFrame(frame);
      return () => {
        cancelAnimationFrame(rafId);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
      };
    }

    if (colorTheme === 'sakura' && sakuraRef.current) {
      const canvas = sakuraRef.current;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;

      const petals = Array.from({ length: 28 }, () => ({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        r: 4 + Math.random() * 5,
        vy: 0.7 + Math.random() * 1.1,
        vx: -0.4 + Math.random() * 0.8,
        rot: Math.random() * Math.PI * 2,
        vrot: (Math.random() - 0.5) * 0.03,
        alpha: 0.45 + Math.random() * 0.4,
      }));
      const fillColor = mode === 'light' ? '#D65B88' : '#FFA8C5';

      const frame = () => {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        for (const p of petals) {
          p.x += p.vx + Math.sin(p.y * 0.015) * 0.35;
          p.y += p.vy;
          p.rot += p.vrot;
          if (p.y > canvas.height + 12) {
            p.y = -12;
            p.x = Math.random() * canvas.width;
          }
          if (p.x > canvas.width + 12) p.x = -12;
          if (p.x < -12) p.x = canvas.width + 12;

          ctx.save();
          ctx.translate(p.x, p.y);
          ctx.rotate(p.rot);
          ctx.globalAlpha = p.alpha;
          ctx.fillStyle = fillColor;
          ctx.beginPath();
          ctx.ellipse(0, 0, p.r, p.r * 0.58, 0, 0, Math.PI * 2);
          ctx.fill();
          ctx.restore();
        }
        rafId = requestAnimationFrame(frame);
      };
      rafId = requestAnimationFrame(frame);
      return () => {
        cancelAnimationFrame(rafId);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
      };
    }

    if (colorTheme === 'winter' && snowRef.current) {
      const canvas = snowRef.current;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;

      const BINS = 36;
      const drifts = new WeakMap<Element, Float32Array>();
      const getBins = (el: Element) => {
        let b = drifts.get(el);
        if (!b) {
          b = new Float32Array(BINS);
          drifts.set(el, b);
        }
        return b;
      };

      const flakes = Array.from({ length: 48 }, () => ({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        r: 1.5 + Math.random() * 2.4,
        vy: 0.65 + Math.random() * 1.15,
        vx: -0.25 + Math.random() * 0.5,
        alpha: 0.55 + Math.random() * 0.4,
      }));

      let cachedElements: Element[] = [];
      let mainPaneEl: Element | null = null;
      let lastDomScan = -1000;

      const driftColor =
        mode === 'light' ? 'rgba(130, 195, 238, 0.72)' : 'rgba(220, 240, 255, 0.85)';
      const flakeColor = mode === 'light' ? '#70B8E8' : '#E3F2FD';

      const frame = (nowTs: number) => {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        if (nowTs - lastDomScan > 350) {
          lastDomScan = nowTs;
          mainPaneEl = document.querySelector('.main-pane');
          cachedElements = Array.from(
            document.querySelectorAll('.surface-card, .hero-connect, .md-list, .hop-row'),
          );
        }

        const paneRect = mainPaneEl ? mainPaneEl.getBoundingClientRect() : null;

        // Recompute bounding rects EVERY frame so snowdrifts stay locked 1:1 during scrolling!
        const visiblePanels: { rect: DOMRect; bins: Float32Array }[] = [];
        for (const el of cachedElements) {
          if (!el.isConnected) continue;
          if ((el as HTMLElement).offsetParent === null) continue;
          const rect = el.getBoundingClientRect();
          if (rect.width <= 40 || rect.height <= 20) continue;
          if (paneRect) {
            if (rect.bottom < paneRect.top || rect.top > paneRect.bottom) continue;
          } else if (rect.bottom < 0 || rect.top > canvas.height) {
            continue;
          }
          visiblePanels.push({ rect, bins: getBins(el) });
        }

        // Clip snow caps to the scrollable .main-pane viewport so they don't overlap the titlebar
        ctx.save();
        if (paneRect) {
          ctx.beginPath();
          ctx.rect(paneRect.left, paneRect.top, paneRect.width, paneRect.height);
          ctx.clip();
        }
        ctx.fillStyle = driftColor;
        for (const p of visiblePanels) {
          const { rect, bins } = p;
          const step = rect.width / BINS;
          ctx.beginPath();
          ctx.moveTo(rect.left + 8, rect.top + 1);
          for (let i = 0; i < BINS; i++) {
            const x = rect.left + (i + 0.5) * step;
            const h = bins[i];
            ctx.lineTo(x, rect.top - h);
            if (bins[i] > 0) bins[i] = Math.max(0, bins[i] - 0.0025);
          }
          ctx.lineTo(rect.right - 8, rect.top + 1);
          ctx.closePath();
          ctx.fill();
        }
        ctx.restore();

        // Falling snowflakes
        for (const f of flakes) {
          const prevY = f.y;
          f.x += f.vx + Math.sin(f.y * 0.02) * 0.25;
          f.y += f.vy;

          let landed = false;
          for (const p of visiblePanels) {
            const { rect, bins } = p;
            if (
              (!paneRect || rect.top >= paneRect.top + 4) &&
              f.x >= rect.left + 6 &&
              f.x <= rect.right - 6 &&
              prevY <= rect.top + 2 &&
              f.y >= rect.top - 2
            ) {
              const idx = Math.min(
                BINS - 1,
                Math.max(0, Math.floor(((f.x - rect.left) / rect.width) * BINS)),
              );
              if (bins[idx] < 6.5) {
                bins[idx] = Math.min(6.5, bins[idx] + f.r * 0.55);
                if (idx > 0) bins[idx - 1] = Math.min(6.5, bins[idx - 1] + f.r * 0.25);
                if (idx < BINS - 1) bins[idx + 1] = Math.min(6.5, bins[idx + 1] + f.r * 0.25);
              }
              landed = true;
              break;
            }
          }

          if (landed || f.y > canvas.height + 8) {
            f.y = -8;
            f.x = Math.random() * canvas.width;
          }
          if (f.x > canvas.width + 8) f.x = -8;
          if (f.x < -8) f.x = canvas.width + 8;

          ctx.globalAlpha = f.alpha;
          ctx.fillStyle = flakeColor;
          ctx.beginPath();
          ctx.arc(f.x, f.y, f.r, 0, Math.PI * 2);
          ctx.fill();
        }
        ctx.globalAlpha = 1;
        rafId = requestAnimationFrame(frame);
      };
      rafId = requestAnimationFrame(frame);
      return () => {
        cancelAnimationFrame(rafId);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
      };
    }

    if (colorTheme === 'bloody' && bloodyRef.current) {
      const canvas = bloodyRef.current;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;

      const streaks = Array.from({ length: 14 }, (_, i) => ({
        x: ((i + 0.5) / 14) * canvas.width + (Math.random() - 0.5) * 30,
        len: 12 + Math.random() * 40,
        maxLen: 45 + Math.random() * 65,
        speed: 0.12 + Math.random() * 0.22,
        w: 2.5 + Math.random() * 3,
      }));

      const drops = Array.from({ length: 18 }, () => ({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        r: 3 + Math.random() * 4.5,
        vy: 1.4 + Math.random() * 2.1,
        alpha: 0.45 + Math.random() * 0.4,
      }));

      const drawTeardrop = (x: number, y: number, r: number, alpha: number) => {
        ctx.save();
        ctx.globalAlpha = alpha;
        ctx.fillStyle = '#C8102E';
        ctx.beginPath();
        ctx.moveTo(x, y - r * 2.1);
        ctx.bezierCurveTo(x + r * 0.85, y - r * 0.6, x + r, y + r * 0.2, x, y + r);
        ctx.bezierCurveTo(x - r, y + r * 0.2, x - r * 0.85, y - r * 0.6, x, y - r * 2.1);
        ctx.fill();
        ctx.fillStyle = 'rgba(255, 160, 170, 0.35)';
        ctx.beginPath();
        ctx.arc(x - r * 0.25, y + r * 0.15, r * 0.22, 0, Math.PI * 2);
        ctx.fill();
        ctx.restore();
      };

      const frame = () => {
        ctx.clearRect(0, 0, canvas.width, canvas.height);

        for (const s of streaks) {
          s.len += s.speed;
          if (s.len >= s.maxLen) {
            drops.push({
              x: s.x,
              y: s.len,
              r: s.w * 0.9,
              vy: 1.8 + Math.random() * 1.4,
              alpha: 0.78,
            });
            if (drops.length > 36) drops.shift();
            s.len = 6 + Math.random() * 12;
            s.x = Math.random() * canvas.width;
          }
          const grad = ctx.createLinearGradient(s.x, 0, s.x, s.len);
          grad.addColorStop(0, 'rgba(130, 8, 22, 0.85)');
          grad.addColorStop(1, 'rgba(210, 20, 44, 0.9)');
          ctx.fillStyle = grad;
          ctx.beginPath();
          ctx.roundRect(s.x - s.w / 2, -4, s.w, s.len, s.w / 2);
          ctx.fill();
          ctx.beginPath();
          ctx.arc(s.x, s.len, s.w * 0.75, 0, Math.PI * 2);
          ctx.fill();
        }

        for (const d of drops) {
          d.y += d.vy;
          d.vy = Math.min(5.2, d.vy + 0.015);
          if (d.y > canvas.height + 20) {
            d.y = -15;
            d.x = Math.random() * canvas.width;
            d.vy = 1.4 + Math.random() * 1.8;
          }
          drawTeardrop(d.x, d.y, d.r, d.alpha);
        }

        rafId = requestAnimationFrame(frame);
      };
      rafId = requestAnimationFrame(frame);
      return () => {
        cancelAnimationFrame(rafId);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
      };
    }

    if (colorTheme === 'radiation' && radiationRef.current) {
      const canvas = radiationRef.current;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;

      const radColor = mode === 'light' ? '#3B7A00' : '#90EA47';

      const drawBiohazard = (x: number, y: number, size: number, rot: number, alpha: number) => {
        ctx.save();
        ctx.translate(x, y);
        ctx.rotate(rot);
        ctx.globalAlpha = alpha;
        ctx.fillStyle = radColor;
        for (let i = 0; i < 3; i++) {
          ctx.save();
          ctx.rotate((i * Math.PI * 2) / 3);
          ctx.beginPath();
          ctx.arc(0, -size * 0.42, size * 0.46, 0, Math.PI * 2);
          ctx.moveTo(size * 0.27, -size * 0.56);
          ctx.arc(0, -size * 0.56, size * 0.27, 0, Math.PI * 2);
          ctx.fill('evenodd');
          ctx.restore();
        }
        ctx.beginPath();
        ctx.arc(0, 0, size * 0.14, 0, Math.PI * 2);
        ctx.fill();
        ctx.restore();
      };

      const items = Array.from({ length: 22 }, () => {
        const speed = 0.65 + Math.random() * 0.95;
        return {
          x: Math.random() * canvas.width,
          y: Math.random() * canvas.height,
          size: 8 + Math.random() * 7,
          vx: -speed * 0.95,
          vy: speed * 0.85,
          rot: Math.random() * Math.PI * 2,
          vrot: (Math.random() - 0.5) * 0.015,
          alpha: 0.18 + Math.random() * 0.24,
        };
      });

      const frame = () => {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        for (const it of items) {
          it.x += it.vx;
          it.y += it.vy;
          it.rot += it.vrot;
          if (it.x < -30 || it.y > canvas.height + 30) {
            if (Math.random() < 0.5) {
              it.x = Math.random() * canvas.width + 40;
              it.y = -24;
            } else {
              it.x = canvas.width + 24;
              it.y = Math.random() * canvas.height - 40;
            }
          }
          drawBiohazard(it.x, it.y, it.size, it.rot, it.alpha);
        }
        rafId = requestAnimationFrame(frame);
      };
      rafId = requestAnimationFrame(frame);
      return () => {
        cancelAnimationFrame(rafId);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
      };
    }

    return undefined;
  }, [colorTheme, mode, disabled]);

  return (
    <>
      <canvas ref={amberRef} id="amber-canvas" className="theme-canvas" aria-hidden="true" />
      <canvas ref={sakuraRef} id="sakura-canvas" className="theme-canvas" aria-hidden="true" />
      <canvas ref={snowRef} id="snow-canvas" className="theme-canvas" aria-hidden="true" />
      <canvas ref={bloodyRef} id="bloody-canvas" className="theme-canvas" aria-hidden="true" />
      <canvas ref={radiationRef} id="radiation-canvas" className="theme-canvas" aria-hidden="true" />
    </>
  );
};
