import { useId } from 'react';
import { cn } from '@/lib/cn';

const grooves = [146, 139, 131, 124, 116, 109, 101, 94, 86, 79];

// A camera above a record deck. The light is the lamp in the room, and only
// the record turns.
export const Picture = ({ playing }: { playing: boolean }) => {
  // The drawing is on the page more than once, and its parts are found by id.
  const id = useId();
  return (
    <svg
      viewBox="0 0 640 360"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden="true"
      className="absolute inset-0 size-full"
    >
      <defs>
        <linearGradient id={`${id}-deck`} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#4a443b" />
          <stop offset="1" stopColor="#1d1a16" />
        </linearGradient>
        <linearGradient id={`${id}-metal`} x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" stopColor="#8d877b" />
          <stop offset=".45" stopColor="#e4dfd2" />
          <stop offset="1" stopColor="#6e685d" />
        </linearGradient>
        <radialGradient id={`${id}-lamp`} cx=".22" cy="0" r="1.05">
          <stop offset="0" stopColor="#ffe9c9" stopOpacity=".34" />
          <stop offset=".5" stopColor="#ffe9c9" stopOpacity=".05" />
          <stop offset="1" stopColor="#000" stopOpacity=".5" />
        </radialGradient>
        <linearGradient id={`${id}-sheen`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#fff" stopOpacity=".2" />
          <stop offset="1" stopColor="#fff" stopOpacity="0" />
        </linearGradient>
        <path id={`${id}-ring`} d="M248 137a45 45 0 1 1-.1 0" />
        <clipPath id={`${id}-disc`}>
          <circle cx="248" cy="182" r="152" />
        </clipPath>
      </defs>

      <rect width="640" height="360" fill="#14120f" />
      <rect x="52" y="-24" width="432" height="412" rx="16" fill={`url(#${id}-deck)`} />
      <rect x="52.5" y="-23.5" width="431" height="411" rx="15.5" fill="none" stroke="#6b6458" />

      <circle cx="248" cy="182" r="167" fill="#0d0c0a" />
      <circle
        cx="248"
        cy="182"
        r="160"
        fill="none"
        stroke="#a49d8f"
        strokeWidth="5"
        strokeDasharray="2.5 5.88"
      />
      <circle cx="248" cy="182" r="152" fill="#121110" />
      {grooves.map(radius => (
        <circle key={radius} cx="248" cy="182" r={radius} fill="none" stroke="#2d2a26" />
      ))}
      <g clipPath={`url(#${id}-disc)`}>
        <path d="M248 182 158 10h92Z" fill={`url(#${id}-sheen)`} />
        <path d="m248 182 90 172h-92Z" fill={`url(#${id}-sheen)`} opacity=".4" />
      </g>

      <g
        className={cn(
          // 33 turns a minute.
          'origin-[248px_182px] animate-spin [animation-duration:1.8s]',
          !playing && '[animation-play-state:paused]',
        )}
      >
        <circle cx="248" cy="182" r="58" fill="#2f6b64" />
        <circle cx="248" cy="182" r="57" fill="none" stroke="#7fb7ae" strokeOpacity=".4" />
        <path d="M190 182a58 58 0 0 0 116 0Z" fill="#e9e3d3" />
        <text fill="#e9e3d3" fontSize="9.5" fontWeight="600" letterSpacing=".9">
          <textPath href={`#${id}-ring`} startOffset="76%">
            Lamplight
          </textPath>
          <textPath href={`#${id}-ring`} startOffset="4%">
            Radio
          </textPath>
        </text>
        <text x="248" y="216" textAnchor="middle" fill="#2b2822" fontSize="11" fontWeight="700">
          Side B
        </text>
      </g>
      <circle cx="248" cy="182" r="4.5" fill="#d8d2c4" />

      <g>
        <circle cx="436" cy="74" r="31" fill="#23201b" stroke="#6b6458" />
        <circle cx="436" cy="74" r="17" fill={`url(#${id}-metal)`} />
        <path
          d="M436 74v118q0 20-15 34l-41 38"
          fill="none"
          stroke="#000"
          strokeOpacity=".4"
          strokeWidth="9"
          strokeLinecap="round"
          transform="translate(6 7)"
        />
        <path
          d="M436 30v162q0 20-15 34l-41 38"
          fill="none"
          stroke={`url(#${id}-metal)`}
          strokeWidth="6.5"
          strokeLinecap="round"
        />
        <rect x="425" y="18" width="22" height="26" rx="4" fill="#b9b2a3" />
        <path d="m392 246 13 14-25 25-15-15Z" fill="#cfc8b9" />
      </g>
      <rect x="452" y="232" width="8" height="120" rx="4" fill="#0f0e0c" />
      <rect x="443" y="284" width="26" height="13" rx="3" fill="#d8d2c4" />

      <rect x="506" y="-24" width="170" height="412" rx="12" fill="#211e1a" stroke="#4a443b" />
      {[64, 122, 180].map((y, row) =>
        [542, 598].map((x, column) => (
          <g key={`${x}-${y}`} transform={`rotate(${row * 38 - column * 64} ${x} ${y})`}>
            <circle cx={x} cy={y} r="17" fill="#38342d" stroke="#5d574c" />
            <path
              d={`M${x} ${y - 15}v9`}
              stroke="#f2f0e9"
              strokeWidth="2.5"
              strokeLinecap="round"
            />
          </g>
        )),
      )}
      {[542, 598].map((x, index) => (
        <g key={x}>
          <rect x={x - 3} y="226" width="6" height="116" rx="3" fill="#0f0e0c" />
          <rect x={x - 15} y={index ? 306 : 240} width="30" height="15" rx="3" fill="#d8d2c4" />
        </g>
      ))}
      <rect width="640" height="360" fill={`url(#${id}-lamp)`} />
    </svg>
  );
};
