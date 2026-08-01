export interface DonutSegment {
    value: number;
    color: string;
}

interface Props {
    segments: DonutSegment[];
    centerValue: string;
    centerLabel: string;
    size?: number;
    stroke?: number;
    /** 紧凑模式使用更小的中心数值字号 */
    compact?: boolean;
}

/** 环形占比图，用于展示各账号额度构成。 */
export default function Donut({ segments, centerValue, centerLabel, size = 168, stroke = 18, compact = false }: Props) {
    const r = (size - stroke) / 2;
    const c = 2 * Math.PI * r;
    const total = segments.reduce((s, x) => s + x.value, 0);
    let acc = 0;
    return (
        <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} className="donut">
            <circle cx={size / 2} cy={size / 2} r={r} fill="none"
                stroke="rgba(226,232,240,0.55)" strokeWidth={stroke} />
            {total > 0 && segments.filter(s => s.value > 0).map((s, i) => {
                const frac = s.value / total;
                const dash = Math.max(frac * c - 1.5, 0.1);
                const el = (
                    <circle key={i}
                        cx={size / 2} cy={size / 2} r={r} fill="none"
                        stroke={s.color} strokeWidth={stroke}
                        strokeDasharray={`${dash} ${c - dash}`}
                        strokeDashoffset={c * 0.25 - acc * c}
                        strokeLinecap="butt"
                        style={{ transition: 'stroke-dashoffset 0.6s cubic-bezier(0.25,0.6,0.3,1), stroke-dasharray 0.6s cubic-bezier(0.25,0.6,0.3,1)' }}
                    />
                );
                acc += frac;
                return el;
            })}
            <text x="50%" y={compact ? '47%' : '46%'} textAnchor="middle"
                className={compact ? 'donut-value sm' : 'donut-value'}>{centerValue}</text>
            <text x="50%" y={compact ? '62%' : '60%'} textAnchor="middle" className="donut-label">{centerLabel}</text>
        </svg>
    );
}
