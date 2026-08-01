import { useState, useEffect, useCallback, useMemo } from 'react';
import { GetAllAccountsCredits, GetAccountCredits } from '../../wailsjs/go/main/App';
import { main } from '../../wailsjs/go/models';
import { fmtNum, paletteColor } from '../utils/format';
import { useWailsEvent } from '../hooks';
import Donut from './Donut';

interface Props {
    session: any;
}

export default function CreditsBalance({ session }: Props) {
    const [accounts, setAccounts] = useState<main.AccountCredits[]>([]);
    const [loading, setLoading] = useState(false);
    const [refreshingIds, setRefreshingIds] = useState<Set<string>>(new Set());
    const [error, setError] = useState('');
    const [lastRefresh, setLastRefresh] = useState(0);

    const fetchAll = useCallback(async () => {
        setLoading(true);
        setError('');
        try {
            const results = await GetAllAccountsCredits();
            setAccounts(results);
            setLastRefresh(Date.now());
        } catch (e: any) {
            setError(e.message || '获取额度失败');
        } finally {
            setLoading(false);
        }
    }, []);

    const refreshOne = useCallback(async (ac: main.AccountCredits) => {
        setRefreshingIds(prev => new Set(prev).add(ac.userId));
        try {
            const credits = await GetAccountCredits(ac.userId);
            setAccounts(prev => prev.map(x => x.userId === ac.userId ? { ...x, credits, error: '' } as any : x));
            setLastRefresh(Date.now());
        } catch (e: any) {
            setAccounts(prev => prev.map(x => x.userId === ac.userId ? { ...x, error: e?.message || String(e) } as any : x));
        } finally {
            setRefreshingIds(prev => {
                const next = new Set(prev);
                next.delete(ac.userId);
                return next;
            });
        }
    }, []);

    useEffect(() => {
        if (!session) return;
        fetchAll();
        // 不再自己设 interval — 靠 EventsOn('credits-update') 接收更新
    }, [session, fetchAll]);

    // 监听 credits-update 事件
    useWailsEvent('credits-update', (results: main.AccountCredits[]) => {
        setAccounts(results);
        setLastRefresh(Date.now());
    });

    const totals = useMemo(() => {
        const list = accounts || [];
        const total = list.reduce((s, ac) => s + (ac.credits?.total_balance || 0), 0);
        const sensitive = list.reduce((s, ac) => s + (ac.credits?.time_sensitive_balance || 0), 0);
        const permanent = list.reduce((s, ac) => s + (ac.credits?.permanent_balance || 0), 0);
        return { total, sensitive, permanent };
    }, [accounts]);

    if (!session) return null;

    const timeSince = lastRefresh ? Math.round((Date.now() - lastRefresh) / 1000) : null;
    const segments = accounts.map((ac, i) => ({
        value: ac.credits?.total_balance || 0,
        color: paletteColor(i),
    }));

    return (
        <div className="setting-section" style={{ marginBottom: 16 }}>
            <div className="setting-section-title" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span>额度概览</span>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    {timeSince !== null && !loading && (
                        <span className="pool-refresh-time">{timeSince < 5 ? '刚刚' : `${timeSince}s前`}</span>
                    )}
                    <button className="btn btn-secondary btn-sm" onClick={fetchAll} disabled={loading}>
                        {loading ? '...' : '刷新全部'}
                    </button>
                </div>
            </div>

            {error && <div style={{ color: '#ef4444', fontSize: 13, padding: '8px 0' }}>{error}</div>}

            {accounts.length > 0 && (
                <div className="credits-overview">
                    <Donut segments={segments} centerValue={fmtNum(totals.total)} centerLabel="总额度"
                        size={120} stroke={14} compact />
                    <div className="credits-overview-right">
                        <div className="credits-totals-row">
                            <div>
                                <div className="card-label">有时效</div>
                                <div className="metric-value warn" style={{ fontSize: 18 }}>{fmtNum(totals.sensitive)}</div>
                            </div>
                            <div>
                                <div className="card-label">永久</div>
                                <div className="metric-value ok" style={{ fontSize: 18 }}>{fmtNum(totals.permanent)}</div>
                            </div>
                            <div>
                                <div className="card-label">账号数</div>
                                <div className="metric-value" style={{ fontSize: 18 }}>{accounts.length}</div>
                            </div>
                        </div>
                        <div className="credits-acct-rows">
                            {accounts.map((ac, i) => (
                                <div key={ac.userId} className="credits-acct-row">
                                    <span className="legend-dot" style={{ background: paletteColor(i) }} />
                                    <span className="legend-name">
                                        {ac.active && <span style={{ color: '#2563eb', marginRight: 4 }}>&#9679;</span>}
                                        {ac.username}
                                    </span>
                                    {ac.credits ? (
                                        <span className="credits-acct-val">{fmtNum(ac.credits.total_balance)}</span>
                                    ) : (
                                        <span className="credits-acct-val muted">{ac.error ? '失败' : '...'}</span>
                                    )}
                                    <button className="btn-copy" style={{ height: 22, padding: '0 8px', fontSize: 11 }}
                                        onClick={() => refreshOne(ac)}
                                        disabled={refreshingIds.has(ac.userId)}>
                                        {refreshingIds.has(ac.userId) ? '...' : '刷新'}
                                    </button>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            )}

            {!accounts.length && !loading && !error && (
                <div style={{ color: '#94a3b8', fontSize: 13, padding: '8px 0' }}>正在查询额度...</div>
            )}
        </div>
    );
}
