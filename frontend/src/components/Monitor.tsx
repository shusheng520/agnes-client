import { useState, useEffect, useCallback, useRef } from 'react';
import { GetMonitorSnapshot, ResetMonitor } from '../../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

interface ModelStats {
    [model: string]: number;
}

interface AccountStats {
    accountId: string;
    username: string;
    requestCount: number;
    successCount: number;
    failureCount: number;
    totalPromptTokens: number;
    totalCompletionTokens: number;
    totalTokens: number;
    avgResponseTimeMs: number;
    lastRequestAt: number;
    weight: number;
    modelStats: ModelStats;
}

interface Snapshot {
    accounts: AccountStats[];
    totalReqs: number;
    totalTokens: number;
    periodSec: number;
}

const fmtNum = (n: number) => n % 1 === 0 ? n.toLocaleString() : n.toFixed(2);
const fmtMs = (ms: number) => ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`;
const fmtPct = (n: number) => `${n.toFixed(1)}%`;
const fmtTime = (ts: number) => {
    if (!ts) return '—';
    const d = new Date(ts);
    return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`;
};

/* ---------- Weight bar ---------- */
function WeightBar({ weight, color }: { weight: number; color: string }) {
    return (
        <div className="weight-bar-track">
            <div className="weight-bar-fill" style={{ width: `${Math.max(weight, 1)}%`, background: color }} />
        </div>
    );
}

/* ---------- Mini sparkline: model pills ---------- */
function ModelPills({ stats }: { stats: ModelStats }) {
    const entries = Object.entries(stats).sort((a, b) => b[1] - a[1]);
    return (
        <div className="model-pills">
            {entries.map(([model, count]) => (
                <span key={model} className="model-pill" title={`${model}: ${count}次`}>
                    {model.length > 16 ? model.slice(0, 14) + '…' : model}
                    <span className="model-pill-count">{count}</span>
                </span>
            ))}
        </div>
    );
}

const ACCT_COLORS = ['#2563eb', '#7c3aed', '#059669', '#d97706', '#0891b2', '#dc2626', '#4f46e5', '#ca8a04'];

export default function Monitor() {
    const [snap, setSnap] = useState<Snapshot | null>(null);
    const [autoRefresh, setAutoRefresh] = useState(true);
    const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

    const fetchData = useCallback(async () => {
        try {
            const s = await GetMonitorSnapshot();
            setSnap(s);
        } catch { }
    }, []);

    // 自动轮询（前端级别，每秒刷新展示）
    useEffect(() => {
        fetchData();
        if (autoRefresh) {
            intervalRef.current = setInterval(fetchData, 3000);
        }
        return () => {
            if (intervalRef.current) {
                clearInterval(intervalRef.current);
                intervalRef.current = null;
            }
        };
    }, [autoRefresh, fetchData]);

    // 监听自动切换事件，刷新一下数据
    useEffect(() => {
        const handler = () => { fetchData(); };
        EventsOn('auto-switch-event', handler);
        return () => { EventsOff('auto-switch-event'); };
    }, [fetchData]);

    const totalOk = snap?.accounts ? snap.accounts.reduce((s, a) => s + a.successCount, 0) : 0;
    const totalFail = snap?.accounts ? snap.accounts.reduce((s, a) => s + a.failureCount, 0) : 0;
    const totalReq = snap ? snap.totalReqs : 0;
    const successRate = totalReq > 0 ? (totalOk / totalReq) * 100 : null;

    return (
        <div className="page">
            <div className="page-header">
                <h1 className="page-title">实时监控</h1>
                <div className="page-actions">
                    {snap && (
                        <span className="pool-refresh-time">
                            {snap.periodSec > 0 ? `统计周期 ${snap.periodSec}s` : '累计数据'}
                        </span>
                    )}
                    <label className="pool-auto-toggle">
                        <input type="checkbox" checked={autoRefresh} onChange={e => setAutoRefresh(e.target.checked)} />
                        <span className="toggle-switch" />
                        <span>实时刷新</span>
                    </label>
                    <button className="btn btn-primary btn-sm" onClick={fetchData}>刷新</button>
                    <button className="btn btn-secondary btn-sm" onClick={async () => {
                        await ResetMonitor();
                        fetchData();
                    }}>清空</button>
                </div>
            </div>

            {/* Summary cards */}
            <div className="metric-grid">
                <div className="metric-card">
                    <div className="card-label">总请求</div>
                    <div className="metric-value accent">{totalReq}</div>
                </div>
                <div className="metric-card">
                    <div className="card-label">成功</div>
                    <div className="metric-value ok">{totalOk}</div>
                </div>
                <div className="metric-card">
                    <div className="card-label">失败</div>
                    <div className="metric-value warn">{totalFail}</div>
                </div>
                <div className="metric-card">
                    <div className="card-label">成功率</div>
                    <div className="metric-value">{successRate !== null ? fmtPct(successRate) : '—'}</div>
                </div>
                <div className="metric-card">
                    <div className="card-label">总 Token</div>
                    <div className="metric-value">{snap ? fmtNum(snap.totalTokens) : '—'}</div>
                </div>
                <div className="metric-card">
                    <div className="card-label">活跃账号</div>
                    <div className="metric-value">{snap ? snap.accounts.length : '—'}</div>
                </div>
            </div>

            {/* Per-account table */}
            {snap && snap.accounts.length > 0 && (
                <div className="monitor-table-wrap">
                    <div className="section-title">账号明细</div>
                    <div className="monitor-table">
                        <div className="monitor-table-header">
                            <span className="col-acct">账号</span>
                            <span className="col-req">请求</span>
                            <span className="col-ok">成功</span>
                            <span className="col-fail">失败</span>
                            <span className="col-lat">平均响应</span>
                            <span className="col-tkn-in">Token 入</span>
                            <span className="col-tkn-out">Token 出</span>
                            <span className="col-tkn-total">Token 总计</span>
                            <span className="col-last">最后请求</span>
                            <span className="col-models">模型</span>
                            <span className="col-wt">比重</span>
                            <span className="col-bar" />
                        </div>
                        {snap.accounts.map((acct, i) => {
                            const color = ACCT_COLORS[i % ACCT_COLORS.length];
                            const failPct = acct.requestCount > 0 ? (acct.failureCount / acct.requestCount) * 100 : 0;
                            return (
                                <div key={acct.accountId} className="monitor-table-row">
                                    <span className="col-acct" title={acct.accountId}>
                                        <span className="acct-dot" style={{ background: color }} />
                                        {acct.username || '(未知)'}
                                    </span>
                                    <span className="col-req">{acct.requestCount}</span>
                                    <span className="col-ok ok-text">{acct.successCount}</span>
                                    <span className="col-fail warn-text">{acct.failureCount}</span>
                                    <span className="col-lat">{fmtMs(acct.avgResponseTimeMs)}</span>
                                    <span className="col-tkn-in">{fmtNum(acct.totalPromptTokens)}</span>
                                    <span className="col-tkn-out">{fmtNum(acct.totalCompletionTokens)}</span>
                                    <span className="col-tkn-total">{fmtNum(acct.totalTokens)}</span>
                                    <span className="col-last">{fmtTime(acct.lastRequestAt)}</span>
                                    <span className="col-models">
                                        {acct.modelStats && Object.keys(acct.modelStats).length > 0
                                            ? <ModelPills stats={acct.modelStats} />
                                            : '—'}
                                    </span>
                                    <span className="col-wt">{fmtPct(acct.weight)}</span>
                                    <span className="col-bar">
                                        <WeightBar weight={acct.weight} color={color} />
                                    </span>
                                </div>
                            );
                        })}
                    </div>
                    {/* Footer summary */}
                    <div className="monitor-table-footer">
                        <span>请求总计: {totalReq} 次</span>
                        <span>成功率: {successRate !== null ? fmtPct(successRate) : '—'}</span>
                        <span>Token: {snap ? fmtNum(snap.totalTokens) : '—'}</span>
                    </div>
                </div>
            )}

            {snap && snap.accounts.length === 0 && (
                <div className="error-card" style={{ marginTop: 16 }}>
                    <h3>暂无数据</h3>
                    <p>还没有 API 请求记录。在"聊天"页面发送消息或通过代理使用后将在此显示。</p>
                </div>
            )}
        </div>
    );
}
