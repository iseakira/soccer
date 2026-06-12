import type { FormationInfo } from "@/lib/types";

interface Props {
  formation: FormationInfo;
  color: string;
  direction: "left" | "right"; // attack direction
}

// Maps 120x80 pitch coords to SVG viewBox
const SVG_W = 200;
const SVG_H = 140;

function pitchToSvg(
  x: number,
  y: number,
  direction: "left" | "right"
): [number, number] {
  // StatsBomb: 120x80, x=0 left, y=0 top
  // For "right" (home attacks right): map directly
  // For "left" (away attacks left): mirror x
  const px = direction === "right" ? x : 120 - x;
  const sx = (px / 120) * SVG_W;
  const sy = (y / 80) * SVG_H;
  return [sx, sy];
}

export default function FormationSVG({ formation, color, direction }: Props) {
  return (
    <svg
      viewBox={`0 0 ${SVG_W} ${SVG_H}`}
      width="100%"
      style={{ maxWidth: 300, background: "#1b5e20", borderRadius: 8 }}
      role="img"
      aria-label={`${formation.formation} formation`}
    >
      {/* Pitch lines */}
      <rect
        x="2"
        y="2"
        width={SVG_W - 4}
        height={SVG_H - 4}
        fill="none"
        stroke="#2e7d32"
        strokeWidth="1"
        rx="2"
      />
      {/* Center line */}
      <line
        x1={SVG_W / 2}
        y1="2"
        x2={SVG_W / 2}
        y2={SVG_H - 2}
        stroke="#2e7d32"
        strokeWidth="1"
      />
      {/* Center circle */}
      <circle
        cx={SVG_W / 2}
        cy={SVG_H / 2}
        r="16"
        fill="none"
        stroke="#2e7d32"
        strokeWidth="1"
      />

      {/* Players */}
      {formation.players.map((p) => {
        const [cx, cy] = pitchToSvg(p.x, p.y, direction);
        return (
          <g key={p.number}>
            <circle cx={cx} cy={cy} r="10" fill={color} opacity="0.9" />
            <text
              x={cx}
              y={cy + 1}
              textAnchor="middle"
              dominantBaseline="central"
              fill="#fff"
              fontSize="8"
              fontWeight="bold"
            >
              {p.number}
            </text>
            <text
              x={cx}
              y={cy + 16}
              textAnchor="middle"
              fill="#ccc"
              fontSize="5"
            >
              {p.name.split(" ").pop()}
            </text>
          </g>
        );
      })}
    </svg>
  );
}
