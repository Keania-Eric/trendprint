// A damped spring: acceleration = stiffness * (target - value) - damping * velocity.
// Tuned like Motion's default physical springs. Writes only the value you pass on.
export function spring(from, to, opts, onUpdate) {
  const stiffness = opts.stiffness ?? 280;
  const damping = opts.damping ?? 26;
  const reduced = opts.reduced;
  if (reduced) {
    onUpdate(to, true);
    return () => {};
  }
  let value = from;
  let velocity = 0;
  let last = performance.now();
  let frame = 0;
  const step = (now) => {
    const dt = Math.min(0.032, (now - last) / 1000 || 0.016);
    last = now;
    const accel = stiffness * (to - value) - damping * velocity;
    velocity += accel * dt;
    value += velocity * dt;
    const done = Math.abs(to - value) < 0.4 && Math.abs(velocity) < 8;
    onUpdate(done ? to : value, done);
    if (!done) frame = requestAnimationFrame(step);
  };
  frame = requestAnimationFrame(step);
  return () => cancelAnimationFrame(frame);
}
