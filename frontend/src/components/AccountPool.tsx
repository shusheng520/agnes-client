import { main } from '../../wailsjs/go/models';
import { useState, useEffect, useCallback, useMemo, useRef, ReactElement } from 'react';
import {
    ListAccounts, RemoveAccount, SwitchAccount, Logout,
    StartLogin, CancelLogin, GetAllAccountsCredits, GetAccountCredits,
    StartCreditsPolling, StopCreditsPolling,
    GetAutoSwitchStatus, SetAutoSwitchConfig,
} from '../../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

interface Props {
    session: main.SessionInfo | null;
    onSessionChange: () => void;
}

interface AccountInfo {
    userId: string;
    username: string;
    email: string;
    authProvider: string;
    bffPublicBaseUrl: string;
    isActive: boolean;
}

interface HistoryPoint {
    t: number;
    total: number;
}

const PALETTE = ['#2563eb', '#7c3aed', '#059669', '#d97706', '#0891b2', '#dc2626', '#4f46e5', '#ca8a04'];
const HISTORY_KEY = 'agnes-credits-history';

const fmtNum = (n: number) => n % 1 === 0 ? n.toLocaleString() : n.toFixed(2);

function loadHistory(): HistoryPoint[] {
    try {
        const raw = localStorage.getItem(HISTORY_KEY);
        if (raw) return JSON.parse(raw);
    } catch { }
    return [];
}

function saveHistory(h: HistoryPoint[]) {
    try { localStorage.setItem(HISTORY_KEY, JSON.stringify(h)); } catch { }
}

/* ---------- SVG Donut ---------- */
function Donut({ segments, size = 168, stroke = 18, centerValue, centerLabel }: {
    segments: { value: number; color: string }[];
    size?: number; stroke?: number;
    centerValue: string; centerLabel: string;
}) {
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
            <text x="50%" y="46%" textAnchor="middle" className="donut-value">{centerValue}</text>
            <text x="50%" y="60%" textAnchor="middle" className="donut-label">{centerLabel}</text>
        </svg>
    );
}

/* ---------- SVG Trend line ---------- */
function TrendChart({ points }: { points: HistoryPoint[] }) {
    const W = 600, H = 150, PAD = { l: 8, r: 8, t: 12, b: 20 };
    if (points.length < 2) {
        return (
            <div className="trend-empty">
                数据积累中 — 每次刷新额度会记录一个采样点，至少需要 2 个点才能绘制趋势
            </div>
        );
    }
    const xs = points.map(p => p.t);
    const ys = points.map(p => p.total);
    const xMin = Math.min(...xs), xMax = Math.max(...xs);
    const yMin = Math.min(...ys), yMax = Math.max(...ys);
    const ySpan = yMax - yMin || 1;
    const xSpan = xMax - xMin || 1;
    const px = (t: number) => PAD.l + ((t - xMin) / xSpan) * (W - PAD.l - PAD.r);
    const py = (v: number) => PAD.t + (1 - (v - yMin) / ySpan) * (H - PAD.t - PAD.b);

    const line = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${px(p.t).toFixed(1)},${py(p.total).toFixed(1)}`).join(' ');
    const area = `${line} L${px(xMax).toFixed(1)},${H - PAD.b} L${px(xMin).toFixed(1)},${H - PAD.b} Z`;
    const last = points[points.length - 1];
    const fmtTime = (t: number) => {
        const d = new Date(t);
        return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
    };

    return (
        <svg viewBox={`0 0 ${W} ${H}`} className="trend-svg" preserveAspectRatio="none">
            <defs>
                <linearGradient id="trendFill" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="rgba(37,99,235,0.22)" />
                    <stop offset="100%" stopColor="rgba(37,99,235,0)" />
                </linearGradient>
            </defs>
            {[0.25, 0.5, 0.75].map(f => (
                <line key={f} x1={PAD.l} x2={W - PAD.r}
                    y1={PAD.t + f * (H - PAD.t - PAD.b)} y2={PAD.t + f * (H - PAD.t - PAD.b)}
                    stroke="rgba(148,163,184,0.18)" strokeDasharray="4 4" />
            ))}
            <path d={area} fill="url(#trendFill)" />
            <path d={line} fill="none" stroke="#2563eb" strokeWidth="2" strokeLinejoin="round" strokeLinecap="round" />
            <circle cx={px(last.t)} cy={py(last.total)} r="3.5" fill="#2563eb" stroke="#fff" strokeWidth="1.5" />
            <text x={PAD.l} y={H - 6} className="trend-tick">{fmtTime(xMin)}</text>
            <text x={W - PAD.r} y={H - 6} textAnchor="end" className="trend-tick">{fmtTime(xMax)}</text>
            <text x={PAD.l} y={PAD.t + 4} className="trend-tick">{fmtNum(yMax)}</text>
            <text x={PAD.l} y={H - PAD.b - 4} className="trend-tick">{fmtNum(yMin)}</text>
        </svg>
    );
}

/* ---------- Mini ring (per-account share) ---------- */
function MiniRing({ frac, color, label }: { frac: number; color: string; label: string }) {
    const size = 48, stroke = 5;
    const r = (size - stroke) / 2;
    const c = 2 * Math.PI * r;
    const dash = Math.max(Math.min(frac, 1) * c, 0.1);
    return (
        <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} className="mini-ring">
            <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="rgba(226,232,240,0.6)" strokeWidth={stroke} />
            <circle cx={size / 2} cy={size / 2} r={r} fill="none"
                stroke={color} strokeWidth={stroke}
                strokeDasharray={`${dash} ${c - dash}`}
                strokeDashoffset={c * 0.25}
                strokeLinecap="round"
                style={{ transition: 'stroke-dasharray 0.5s cubic-bezier(0.25,0.6,0.3,1)' }}
            />
            <text x="50%" y="54%" textAnchor="middle" className="mini-ring-text">{label}</text>
        </svg>
    );
}

const refreshIcon: ReactElement = (
    <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <polyline points="23 4 23 10 17 10" />
        <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
    </svg>
);

export default function AccountPool({ session, onSessionChange }: Props) {
    const [accounts, setAccounts] = useState<AccountInfo[]>([]);
    const [loading, setLoading] = useState(true);
    const [loginInProgress, setLoginInProgress] = useState(false);
    const [removing, setRemoving] = useState<string | null>(null);
    const [switching, setSwitching] = useState<string | null>(null);

    const [creditsMap, setCreditsMap] = useState<Map<string, main.AccountCredits>>(new Map());
    const [creditsLoading, setCreditsLoading] = useState(false);
    const [refreshingIds, setRefreshingIds] = useState<Set<string>>(new Set());
    const [autoRefresh, setAutoRefresh] = useState(false);
    const [lastRefresh, setLastRefresh] = useState(0);
    const [history, setHistory] = useState<HistoryPoint[]>(loadHistory);
    const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);
    const initialFetched = useRef(false);

    // Auto-switch state
    const [autoSwitchEnabled, setAutoSwitchEnabled] = useState(false);
    const [autoSwitchThreshold, setAutoSwitchThreshold] = useState(10);
    const [autoSwitchExhausted, setAutoSwitchExhausted] = useState(false);
    const [autoSwitchCurrent, setAutoSwitchCurrent] = useState('');
    const [autoSwitchLog, setAutoSwitchLog] = useState<string[]>([]);
    const [autoSwitchConfiguring, setAutoSwitchConfiguring] = useState(false);
    const [actionError, setActionError] = useState('');

    const refreshAccounts = useCallback(async () => {
        try {
            const list = await ListAccounts();
            setAccounts(list);
            setActionError('');
        } catch (e: any) {
            setActionError('加载账号列表失败: ' + (e.message || e));
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => { refreshAccounts(); }, [session, refreshAccounts]);

    useEffect(() => {
        const handler = (result: any) => {
            setLoginInProgress(false);
            if (result.success) onSessionChange();
        };
        EventsOn('login-result', handler);
        return () => { EventsOff('login-result'); };
    }, [onSessionChange]);

    const recordSample = useCallback((map: Map<string, main.AccountCredits>) => {
        const total = Array.from(map.values()).reduce((s, ac) => s + (ac.credits?.total_balance || 0), 0);
        if (total <= 0) return;
        setHistory(prev => {
            const last = prev[prev.length - 1];
            if (last && last.total === total && Date.now() - last.t < 30000) return prev;
            const next = [...prev, { t: Date.now(), total }].slice(-120);
            saveHistory(next);
            return next;
        });
    }, []);

    const applyResults = useCallback((results: main.AccountCredits[]) => {
        const map = new Map<string, main.AccountCredits>();
        results.forEach(r => map.set(r.userId, r));
        setCreditsMap(map);
        setLastRefresh(Date.now());
        recordSample(map);
    }, [recordSample]);

    useEffect(() => {
        const handler = (results: main.AccountCredits[]) => applyResults(results);
        EventsOn('credits-update', handler);
        return () => { EventsOff('credits-update'); };
    }, [applyResults]);

    // Auto-switch event listener
    useEffect(() => {
        const handler = (evt: any) => {
            if (evt.success) {
                setAutoSwitchLog(prev => {
                    const next = [...prev, `${evt.fromUsername} → ${evt.toUsername} (${evt.reason})`];
                    return next.slice(-50);
                });
                // Refresh account list to reflect new active
                refreshAccounts();
            } else {
                setAutoSwitchLog(prev => [...prev, `❌ ${evt.reason || '切换失败'}`].slice(-50));
            }
        };
        EventsOn('auto-switch-event', handler);
        return () => { EventsOff('auto-switch-event'); };
    }, [refreshAccounts]);

    // Auto-switch status listener
    useEffect(() => {
        const handler = (st: any) => {
            setAutoSwitchEnabled(st.enabled);
            setAutoSwitchThreshold(st.threshold);
            setAutoSwitchExhausted(st.exhausted);
            setAutoSwitchCurrent(st.currentUserId);
        };
        EventsOn('auto-switch-status', handler);
        return () => { EventsOff('auto-switch-status'); };
    }, []);

    // Load initial auto-switch status
    useEffect(() => {
        GetAutoSwitchStatus().then(st => {
            setAutoSwitchEnabled(st.enabled);
            setAutoSwitchThreshold(st.threshold);
            setAutoSwitchExhausted(st.exhausted);
            setAutoSwitchCurrent(st.currentUserId);
        }).catch(() => {});
    }, []);

    const fetchAllCredits = useCallback(async () => {
        setCreditsLoading(true);
        try {
            const results = await GetAllAccountsCredits();
            applyResults(results);
            setActionError('');
        } catch (e: any) {
            setActionError('查询额度失败: ' + (e.message || e));
        } finally {
            setCreditsLoading(false);
        }
    }, [applyResults]);

    // First load: fetch credits automatically
    useEffect(() => {
        if (accounts.length > 0 && !initialFetched.current) {
            initialFetched.current = true;
            fetchAllCredits();
        }
    }, [accounts, fetchAllCredits]);

    // Auto-refresh polling — 只在 autoRefresh=true 时轮询
    useEffect(() => {
        if (autoRefresh) {
            StartCreditsPolling();
        } else {
            StopCreditsPolling();
        }
        return () => { StopCreditsPolling(); };
    }, [autoRefresh]);

    // Single-account refresh
    const refreshOne = useCallback(async (acc: AccountInfo) => {
        setRefreshingIds(prev => new Set(prev).add(acc.userId));
        try {
            const credits = await GetAccountCredits(acc.userId);
            setCreditsMap(prev => {
                const map = new Map(prev);
                map.set(acc.userId, {
                    userId: acc.userId, username: acc.username, email: acc.email,
                    active: acc.isActive, credits, error: '',
                } as any);
                recordSample(map);
                return map;
            });
            setLastRefresh(Date.now());
        } catch (e: any) {
            setCreditsMap(prev => {
                const map = new Map(prev);
                map.set(acc.userId, {
                    userId: acc.userId, username: acc.username, email: acc.email,
                    active: acc.isActive, error: e?.message || String(e),
                } as any);
                return map;
            });
        } finally {
            setRefreshingIds(prev => {
                const next = new Set(prev);
                next.delete(acc.userId);
                return next;
            });
        }
    }, [recordSample]);

    const handleLogin = useCallback(async () => {
        setLoginInProgress(true);
        try {
            setActionError('');
            await StartLogin();
        } catch (e: any) {
            setActionError('启动登录失败: ' + (e.message || e));
            setLoginInProgress(false);
        }
    }, []);

    const handleCancelLogin = useCallback(async () => {
        await CancelLogin();
        setLoginInProgress(false);
    }, []);

    const handleSwitch = useCallback(async (userId: string) => {
        setSwitching(userId);
        try {
            await SwitchAccount(userId);
            setActionError('');
            onSessionChange();
        } catch (e: any) {
            setActionError('切换账号失败: ' + (e.message || e));
        } finally { setSwitching(null); }
    }, [onSessionChange]);

    const handleRemove = useCallback(async (userId: string) => {
        setRemoving(userId);
        try {
            await RemoveAccount(userId);
            setActionError('');
            onSessionChange();
        } catch (e: any) {
            setActionError('删除账号失败: ' + (e.message || e));
        } finally { setRemoving(null); }
    }, [onSessionChange]);

    /* ---------- Derived metrics ---------- */
    const stats = useMemo(() => {
        const vals = Array.from(creditsMap.values());
        const ok = vals.filter(v => v.credits);
        const failed = vals.filter(v => v.error);
        const total = ok.reduce((s, v) => s + (v.credits!.total_balance || 0), 0);
        const sensitive = ok.reduce((s, v) => s + (v.credits!.time_sensitive_balance || 0), 0);
        const permanent = ok.reduce((s, v) => s + (v.credits!.permanent_balance || 0), 0);
        const daily = ok.reduce((s, v) => s + (v.credits!.daily_free_credits || 0), 0);
        const queried = ok.length + failed.length;
        const successRate = queried > 0 ? (ok.length / queried) * 100 : null;
        return { total, sensitive, permanent, daily, okCount: ok.length, failedCount: failed.length, queried, successRate };
    }, [creditsMap]);

    const delta = useMemo(() => {
        if (history.length < 2) return null;
        return history[history.length - 1].total - history[history.length - 2].total;
    }, [history]);

    const accountColor = useMemo(() => {
        const m = new Map<string, string>();
        accounts.forEach((a, i) => m.set(a.userId, PALETTE[i % PALETTE.length]));
        return m;
    }, [accounts]);

    const donutSegments = useMemo(() =>
        accounts.map(a => ({
            value: creditsMap.get(a.userId)?.credits?.total_balance || 0,
            color: accountColor.get(a.userId) || PALETTE[0],
        })), [accounts, creditsMap, accountColor]);

    const timeSince = lastRefresh ? Math.round((Date.now() - lastRefresh) / 1000) : null;

    return (
        <div className="page">
            <div className="page-header">
                <h1 className="page-title">号池</h1>
                <div className="page-actions">
                    {timeSince !== null && !creditsLoading && (
                        <span className="pool-refresh-time">{timeSince < 5 ? '刚刚更新' : `${timeSince}s 前更新`}</span>
                    )}
                    <label className="pool-auto-toggle">
                        <input type="checkbox" checked={autoRefresh} onChange={e => setAutoRefresh(e.target.checked)} />
                        <span className="toggle-switch" />
                        <span>自动刷新</span>
                    </label>
                    <button className="btn btn-secondary" onClick={fetchAllCredits} disabled={creditsLoading}>
                        {creditsLoading ? '查询中...' : '刷新全部'}
                    </button>
                    {loginInProgress ? (
                        <button className="btn btn-secondary" onClick={handleCancelLogin}>取消</button>
                    ) : (
                        <button className="btn btn-primary" onClick={handleLogin}>添加账号</button>
                    )}
                </div>
            </div>

            {actionError && <div className="error-card"><h3>操作失败</h3><p>{actionError}</p></div>}

            {loading && <div className="loading-card"><p>加载中...</p></div>}

            {!loading && accounts.length === 0 && (
                <div className="error-card">
                    <h3>号池为空</h3>
                    <p>点击"添加账号"通过浏览器登录 Agnes。</p>
                </div>
            )}

            {accounts.length > 0 && (
                <>
                    {/* Metric cards */}
                    <div className="metric-grid">
                        <div className="metric-card">
                            <div className="card-label">总额度</div>
                            <div className="metric-value accent">{fmtNum(stats.total)}</div>
                            {delta !== null && delta !== 0 && (
                                <div className={`metric-delta ${delta > 0 ? 'up' : 'down'}`}>
                                    {delta > 0 ? '▲' : '▼'} {fmtNum(Math.abs(delta))} 较上次
                                </div>
                            )}
                        </div>
                        <div className="metric-card">
                            <div className="card-label">有时效额度</div>
                            <div className="metric-value warn">{fmtNum(stats.sensitive)}</div>
                            <div className="metric-sub">占比 {stats.total > 0 ? ((stats.sensitive / stats.total) * 100).toFixed(1) : '0'}%</div>
                        </div>
                        <div className="metric-card">
                            <div className="card-label">永久额度</div>
                            <div className="metric-value ok">{fmtNum(stats.permanent)}</div>
                            <div className="metric-sub">占比 {stats.total > 0 ? ((stats.permanent / stats.total) * 100).toFixed(1) : '0'}%</div>
                        </div>
                        <div className="metric-card">
                            <div className="card-label">查询成功率</div>
                            <div className="metric-value">{stats.successRate !== null ? `${stats.successRate.toFixed(0)}%` : '—'}</div>
                            <div className="metric-sub">{stats.okCount}/{accounts.length} 个账号在线</div>
                        </div>
                    </div>

                    {/* Charts row */}
                    <div className="chart-row">
                        <div className="glass-card chart-card">
                            <div className="chart-title">额度分布</div>
                            <div className="donut-wrap">
                                <Donut segments={donutSegments}
                                    centerValue={fmtNum(stats.total)} centerLabel="总额度" />
                                <div className="legend">
                                    {accounts.map(a => {
                                        const v = creditsMap.get(a.userId)?.credits?.total_balance || 0;
                                        const pct = stats.total > 0 ? (v / stats.total) * 100 : 0;
                                        return (
                                            <div key={a.userId} className="legend-item">
                                                <span className="legend-dot" style={{ background: accountColor.get(a.userId) }} />
                                                <span className="legend-name" title={a.email}>{a.username || a.email}</span>
                                                <span className="legend-val">{fmtNum(v)} · {pct.toFixed(1)}%</span>
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        </div>
                        <div className="glass-card chart-card">
                            <div className="chart-title-row">
                                <div className="chart-title">额度趋势</div>
                                {history.length > 1 && (
                                    <button className="btn btn-ghost btn-sm" onClick={() => { setHistory([]); saveHistory([]); }}>
                                        清空记录
                                    </button>
                                )}
                            </div>
                            <TrendChart points={history} />
                        </div>
                    </div>

                    {/* Account list */}
                    <div className="section-title" style={{ marginTop: 4 }}>账号明细</div>
                    <div className="acct-list">
                        {accounts.map(acc => {
                            const ac = creditsMap.get(acc.userId);
                            const credits = ac?.credits;
                            const error = ac?.error;
                            const share = stats.total > 0 && credits ? credits.total_balance / stats.total : 0;
                            const color = accountColor.get(acc.userId) || PALETTE[0];
                            const isRefreshing = refreshingIds.has(acc.userId);

                            return (
                                <div key={acc.userId} className={`glass-card acct-card ${acc.isActive ? 'account-active' : ''}`}>
                                    <MiniRing frac={share} color={color}
                                        label={credits ? `${(share * 100).toFixed(0)}%` : '—'} />
                                    <div className="acct-info">
                                        <div className="acct-name-row">
                                            <strong>{acc.username || '(无用户名)'}</strong>
                                            {acc.isActive && <span className="account-badge">当前</span>}
                                            {credits && credits.level > 0 && (
                                                <span className="account-badge level">{credits.level_name || `Lv.${credits.level}`}</span>
                                            )}
                                        </div>
                                        <div className="acct-email">{acc.email}</div>
                                        {credits && (
                                            <div className="acct-chips">
                                                <span>时效 <b className="warn-text">{fmtNum(credits.time_sensitive_balance)}</b></span>
                                                <span>永久 <b className="ok-text">{fmtNum(credits.permanent_balance)}</b></span>
                                                <span>每日免费 <b>{fmtNum(credits.daily_free_credits)}</b></span>
                                                <span>订阅 <b>{fmtNum(credits.subscription_credits)}</b></span>
                                            </div>
                                        )}
                                        {error && <div className="acct-error">查询失败: {error}</div>}
                                    </div>
                                    <div className="acct-balance">
                                        {credits && (
                                            <div className="acct-total" style={{ color }}>{fmtNum(credits.total_balance)}</div>
                                        )}
                                        {!credits && !error && <div className="acct-total muted">—</div>}
                                    </div>
                                    <div className="acct-actions">
                                        <button className="btn btn-sm btn-secondary btn-icon-refresh"
                                            onClick={() => refreshOne(acc)}
                                            disabled={isRefreshing}
                                            title="单独刷新该账号额度">
                                            <span className={isRefreshing ? 'spin' : ''}>{refreshIcon}</span>
                                            {isRefreshing ? '刷新中' : '刷新'}
                                        </button>
                                        {!acc.isActive && (
                                            <button className="btn btn-sm btn-primary"
                                                onClick={() => handleSwitch(acc.userId)}
                                                disabled={switching === acc.userId}>
                                                {switching === acc.userId ? '...' : '切换'}
                                            </button>
                                        )}
                                        {accounts.length > 1 && (
                                            <button className="btn btn-sm btn-danger"
                                                onClick={() => handleRemove(acc.userId)}
                                                disabled={removing === acc.userId}>
                                                {removing === acc.userId ? '...' : '删除'}
                                            </button>
                                        )}
                                    </div>
                                </div>
                            );
                        })}
                    </div>

                    {/* Auto-switch section */}
                    <div className="glass-card auto-switch-card">
                        <div className="auto-switch-header">
                            <h3 className="auto-switch-title">自动切换</h3>
                            {autoSwitchExhausted && (
                                <span className="auto-switch-badge exhausted">已耗尽</span>
                            )}
                            {autoSwitchEnabled && !autoSwitchExhausted && (
                                <span className="auto-switch-badge active">运行中</span>
                            )}
                        </div>
                        <div className="auto-switch-body">
                            <label className="pool-auto-toggle">
                                <input type="checkbox"
                                    checked={autoSwitchEnabled}
                                    onChange={async e => {
                                        const on = e.target.checked;
                                        setAutoSwitchEnabled(on);
                                        setAutoSwitchConfiguring(true);
                                        try {
                                            await SetAutoSwitchConfig(on, autoSwitchThreshold);
                                        } catch (err: any) {
                                            setActionError('保存自动切换配置失败: ' + (err.message || err));
                                        }
                                        setAutoSwitchConfiguring(false);
                                    }} />
                                <span className="toggle-switch" />
                                <span>启用自动切换</span>
                            </label>
                            <div className="auto-switch-threshold">
                                <label>额度阈值</label>
                                <div className="threshold-input-row">
                                    <input type="number" className="input threshold-input"
                                        value={autoSwitchThreshold}
                                        min={0}
                                        max={10000}
                                        step={1}
                                        onChange={e => setAutoSwitchThreshold(Number(e.target.value))}
                                        onBlur={async () => {
                                            setAutoSwitchConfiguring(true);
                                            try {
                                                await SetAutoSwitchConfig(autoSwitchEnabled, autoSwitchThreshold);
                                            } catch (err: any) {
                                                setActionError('保存自动切换配置失败: ' + (err.message || err));
                                            }
                                            setAutoSwitchConfiguring(false);
                                        }}
                                        disabled={autoSwitchConfiguring} />
                                    <span className="threshold-unit">当账号额度 ≤ 此值时自动切换到下一个</span>
                                </div>
                            </div>
                            {autoSwitchEnabled && (
                                <div className="auto-switch-info">
                                    <div className="auto-switch-info-row">
                                        <span className="info-label">轮询间隔</span>
                                        <span className="info-value">30 秒</span>
                                    </div>
                                    <div className="auto-switch-info-row">
                                        <span className="info-label">当前账号</span>
                                        <span className="info-value">
                                            {accounts.find(a => a.userId === autoSwitchCurrent)?.username || autoSwitchCurrent || '无'}
                                        </span>
                                    </div>
                                    <div className="auto-switch-info-row">
                                        <span className="info-label">可用账号</span>
                                        <span className="info-value">{accounts.length} 个</span>
                                    </div>
                                </div>
                            )}
                            {autoSwitchLog.length > 0 && (
                                <div className="auto-switch-log">
                                    <div className="log-label">切换记录</div>
                                    <div className="log-entries">
                                        {autoSwitchLog.map((entry, i) => (
                                            <div key={i} className="log-entry">{entry}</div>
                                        ))}
                                    </div>
                                    <button className="btn btn-ghost btn-sm" onClick={() => setAutoSwitchLog([])}>
                                        清空
                                    </button>
                                </div>
                            )}
                        </div>
                    </div>

                    <div className="quick-actions" style={{ marginTop: 16 }}>
                        {loginInProgress ? (
                            <button className="btn btn-secondary" onClick={handleCancelLogin}>取消登录</button>
                        ) : (
                            <button className="btn btn-secondary" onClick={handleLogin}>添加另一个账号</button>
                        )}
                        <button className="btn btn-danger btn-sm" onClick={async () => {
                            await Logout();
                            onSessionChange();
                        }}>退出登录</button>
                    </div>
                </>
            )}

        </div>
    );
}
