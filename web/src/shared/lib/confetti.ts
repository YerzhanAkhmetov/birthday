// Салют из макета: конфетти разлетаются от точки. prefers-reduced-motion — без салюта.
const reduce = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

export function confetti(x: number, y: number, count = 70) {
  if (reduce())
    return;
  const css = getComputedStyle(document.documentElement);
  const colors = [
    '--pink-d',
    '--blue-d',
    '--green-d',
    '--yellow-d',
    '--pink',
    '--blue',
    '--yellow',
  ].map(v => css.getPropertyValue(v));
  for (let i = 0; i < count; i++) {
    const el = document.createElement('div');
    el.className = 'cf';
    const w = 6 + Math.random() * 6;
    const h = Math.random() < 0.5
      ? w
      : w * 0.45;
    Object.assign(el.style, {
      left: `${x}px`,
      top: `${y}px`,
      width: `${w}px`,
      height: `${h}px`,
      background: colors[i % colors.length],
      borderRadius: Math.random() < 0.35
        ? '50%'
        : '2px',
    });
    document.body.append(el);
    const a = Math.random() * Math.PI * 2;
    const v = 120 + Math.random() * 220;
    const dx = Math.cos(a) * v;
    const up = -(140 + Math.random() * 200);
    const rot = (Math.random() - 0.5) * 900;
    const anim = el.animate(
      [
        { transform: 'translate(-50%,-50%) rotate(0deg)', opacity: 1 },
        { transform: `translate(calc(-50% + ${dx * 0.7}px), calc(-50% + ${up}px)) rotate(${rot * 0.5}deg)`, opacity: 1, offset: 0.35 },
        { transform: `translate(calc(-50% + ${dx}px), calc(-50% + ${up + 380 + Math.random() * 200}px)) rotate(${rot}deg)`, opacity: 0 },
      ],
      { duration: 1400 + Math.random() * 700, easing: 'cubic-bezier(0.23, 1, 0.32, 1)' },
    );
    anim.onfinish = () => el.parentNode?.removeChild(el);
  }
}

export function partyFrom(el: HTMLElement) {
  const r = el.getBoundingClientRect();
  confetti(r.left + r.width / 2, r.top + r.height / 2);
}
