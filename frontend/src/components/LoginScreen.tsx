import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Terminal } from '@xterm/xterm';
import '@xterm/css/xterm.css';

// ANSI-Frames (ABC-Mix + Matrix vibe). Frames rotate in the terminal;
// Below, we render the actual login form in two HTML inputs under the terminal.
const FRAME_SET = [
  `
\x1b[1;36m
 ████ UltimaBBS ████
 ██ Elite Access ██
\x1b[1;35m
 Welcome, ELiTe. Your access awaits.
\x1b[0m
\x1b[1;33m
 [+] Handle: ________________________
 [+] Password: _____________________
\x1b[0m
  `,
  `
\x1b[2J\x1b[H
\x1b[1;36m
 █▀▀█ █▀▀ █▀▀ █▀▀ █▀▀ █▄▄▄
 █░░█ █▀▀ █▀▀ █▀▀ █░░ █▄▄▄
 █▀▀█ ▀▀▀ ▀▀▀ ▀▀▀ ▀▀▀ ▄▄▄▄
\x1b[1;35m
 Booting UltimaBBS...  [|||--]
\x1b[0m
\x1b[1;36m
 Handle: _____________________________
 Password: __________________________
\x1b[0m
  `,
  `
\x1b[1;36m
 ███╗   ██╗██╗   ██╗███████╗
 ████╗  ██║██║   ██║██╔════╝
 ██╔██╗ ██║██║   ██║█████╗  
 ██║╚██╗██║██║   ██║██╔══╝  
 ██║ ╚████║╚██████╔╝███████╗
\x1b[1;35m
 Ready. Elite shell awaits.
\x1b[0m
\x1b[1;33m
 Handle: ____________________________
 Password: __________________________
\x1b[0m
  `,
];

const FRAME_INTERVAL_MS = 350;

type Props = {
  onSubmit?: (handle: string, password: string) => void;
};

export const LoginScreen: React.FC<Props> = ({ onSubmit }) => {
  const terminalRef = useRef<Terminal | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);
  const [frameIndex, setFrameIndex] = useState(0);
  const [handle, setHandle] = useState('');
  const [password, setPassword] = useState('');
  const [inputActive, setInputActive] = useState<'idle'|'prompt'|'typing'>('idle');

  // Init Terminal
  useEffect(() => {
    if (!containerRef.current) return;
    const term = new Terminal({ rows: 24, cols: 80, cursorBlink: true });
    term.open(containerRef.current);
    terminalRef.current = term;

    // Frame loop
    const interval = setInterval(() => {
      const nextIdx = (frameIndex + 1) % FRAME_SET.length;
      setFrameIndex(nextIdx);
      renderFrame(term, nextIdx);
    }, FRAME_INTERVAL_MS);

    renderFrame(term, 0);

    // Start input phase after a moment
    const t = setTimeout(() => {
      setInputActive('prompt');
      renderFrame(term, frameIndex);
    }, 600);

    return () => {
      clearInterval(interval);
      clearTimeout(t);
      term.dispose();
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Render a frame into the terminal
  function renderFrame(term: Terminal, idx: number) {
    const frame = FRAME_SET[idx];
    term.reset();
    term.write(frame);
  }

  function submit() {
    if (handle.trim() || password.trim()) {
      onSubmit?.(handle, password);
    }
  }

  const canSubmit = useMemo(() => {
    return handle.trim().length > 0 && password.length > 0;
  }, [handle, password]);

  return (
    <div style={{ width: '100%', minHeight: '100vh', background: '#000', color: '#0ff', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', fontFamily: 'monospace' }}>
      <div ref={containerRef} style={{ width: '100%', maxWidth: 900, padding: 16 }} />
      <div style={{ width: '100%', maxWidth: 900, padding: '8px 16px', display: 'flex', gap: 12, alignItems: 'center', justifyContent: 'center' }}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '40%' }}>
          <label style={{ fontSize: 12, color: '#0ff' }}>Handle</label>
          <input
            aria-label="Handle"
            value={handle}
            onChange={(e) => {
              if (e.target.value.length <= 24) setHandle(e.target.value);
            }}
            onFocus={() => setInputActive('typing')}
            style={{ width: '100%', padding: '10px 12px', borderRadius: 6, border: '1px solid #0ff', background: '#111', color: '#0ff', outline: 'none', fontFamily: 'monospace' }}
            placeholder="Enter handle"
          />
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, width: '40%' }}>
          <label style={{ fontSize: 12, color: '#0ff' }}>Password</label>
          <input
            aria-label="Password"
            type="password"
            value={password}
            onChange={(e) => {
              if (e.target.value.length <= 32) setPassword(e.target.value);
            }}
            onFocus={() => setInputActive('typing')}
            style={{ width: '100%', padding: '10px 12px', borderRadius: 6, border: '1px solid #0ff', background: '#111', color: '#0f0', outline: 'none', fontFamily: 'monospace' }}
            placeholder="Enter password"
          />
        </div>
        <div>
          <button onClick={submit} disabled={!canSubmit} style={{ marginLeft: 8, padding: '10px 14px', borderRadius: 6, border: '1px solid #0ff', background: canSubmit ? '#0f0' : '#333', color: '#000', fontWeight: 'bold', cursor: canSubmit ? 'pointer' : 'not-allowed' }}>
            Login
          </button>
        </div>
      </div>
      <div style={{ height: 12 }} />
      <div style={{ fontSize: 12, color: '#0f0', opacity: 0.8, textAlign: 'center' }}>Matrix vibe. Elite access. 1337-ready.</div>
    </div>
  );
};

// Usage tip: <LoginScreen onSubmit={(h,p)=>{ /* auth */ }} />
