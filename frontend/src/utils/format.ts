// 各页面共用的数值 / 时间格式化工具与配色。

export const fmtNum = (n: number) => n % 1 === 0 ? n.toLocaleString() : n.toFixed(2);

export const fmtMs = (ms: number) => ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`;

export const fmtPct = (n: number) => `${n.toFixed(1)}%`;

const pad2 = (n: number) => String(n).padStart(2, '0');

/** HH:MM */
export const fmtHM = (ts: number) => {
    const d = new Date(ts);
    return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
};

/** HH:MM:SS，ts 为 0 时返回占位符 */
export const fmtHMS = (ts: number) => {
    if (!ts) return '—';
    const d = new Date(ts);
    return `${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
};

/** 账号配色，按索引循环取用 */
export const PALETTE = ['#2563eb', '#7c3aed', '#059669', '#d97706', '#0891b2', '#dc2626', '#4f46e5', '#ca8a04'];

export const paletteColor = (i: number) => PALETTE[i % PALETTE.length];
