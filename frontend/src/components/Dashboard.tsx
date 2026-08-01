import { main } from '../../wailsjs/go/models';
import { RunDiagnostics, GetApiUrl, GetApiToken, ListModels, GetSettings, ListAccounts } from '../../wailsjs/go/main/App';
import { useState, useEffect, ReactElement } from 'react';
import CreditsBalance from './CreditsBalance';

interface Props {
    session: main.SessionInfo | null;
    loading: boolean;
    error: string;
    onRetry: () => void;
    onNavigate?: (page: string) => void;
    onLogin?: () => void;
    onCancelLogin?: () => void;
    loginInProgress?: boolean;
    onLogout?: () => void;
}

const ic = {
    user: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" /><circle cx="12" cy="7" r="4" /></svg>,
    signal: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M5 12.55a11 11 0 0 1 14.08 0" /><path d="M1.42 9a16 16 0 0 1 21.16 0" /><path d="M8.53 16.11a6 6 0 0 1 6.95 0" /><line x1="12" y1="20" x2="12.01" y2="20" /></svg>,
    layers: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polygon points="12 2 2 7 12 12 22 7 12 2" /><polyline points="2 17 12 22 22 17" /><polyline points="2 12 12 17 22 12" /></svg>,
    server: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="2" y="2" width="20" height="8" rx="2" /><rect x="2" y="14" width="20" height="8" rx="2" /><line x1="6" y1="6" x2="6.01" y2="6" /><line x1="6" y1="18" x2="6.01" y2="18" /></svg>,
    link: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" /><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" /></svg>,
    check: <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" /><polyline points="22 4 12 14.01 9 11.01" /></svg>,
};

const providerLabel: Record<string, string> = {
    google: 'Google', github: 'GitHub', email: '邮箱', apple: 'Apple', phone: '手机号',
};

function greeting(): string {
    const h = new Date().getHours();
    if (h < 6) return '夜深了';
    if (h < 12) return '早上好';
    if (h < 14) return '中午好';
    if (h < 18) return '下午好';
    return '晚上好';
}

export default function Dashboard({ session, loading, error, onRetry, onNavigate, onLogin, onCancelLogin, loginInProgress, onLogout }: Props) {
    const [checks, setChecks] = useState<any[] | null>(null);
    const [checking, setChecking] = useState(false);
    const [apiUrl, setApiUrl] = useState('');
    const [apiToken, setApiToken] = useState('');
    const [copiedField, setCopiedField] = useState('');
    const [modelCount, setModelCount] = useState<number | null>(null);
    const [proxy, setProxy] = useState<{ enabled: boolean; port: number } | null>(null);
    const [accountMeta, setAccountMeta] = useState<{ count: number; provider: string }>({ count: 0, provider: '' });

    useEffect(() => {
        if (!session) return;
        GetApiUrl().then(setApiUrl).catch(e => console.error('获取 API 地址失败', e));
        GetApiToken().then(setApiToken).catch(e => console.error('获取 API Token 失败', e));
        ListModels().then(ms => setModelCount(ms.length)).catch(e => {
            console.error('获取模型列表失败', e);
            setModelCount(null);
        });
        GetSettings().then(s => setProxy({ enabled: s.proxyEnabled, port: s.proxyPort }))
            .catch(e => console.error('读取设置失败', e));
        ListAccounts().then(list => {
            const me = list.find(a => a.userId === session.userId);
            setAccountMeta({ count: list.length, provider: me?.authProvider || '' });
        }).catch(e => console.error('加载账号列表失败', e));
    }, [session]);

    async function runChecks() {
        setChecking(true);
        try {
            const results = await RunDiagnostics('');
            setChecks(results);
        } catch (e: any) {
            setChecks([{ name: '诊断失败', status: 'fail', message: e.message }]);
        } finally {
            setChecking(false);
        }
    }

    async function copy(text: string, field: string) {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedField(field);
            setTimeout(() => setCopiedField(''), 2000);
        } catch {}
    }

    const maskedToken = apiToken
        ? apiToken.substring(0, 20) + '...' + apiToken.substring(apiToken.length - 8)
        : '';

    if (loading) {
        return (
            <div className="page">
                <h1 className="page-title">仪表盘</h1>
                <div className="loading-card">
                    <p>正在连接 Agnes 服务...</p>
                </div>
            </div>
        );
    }

    if (error && !session) {
        return (
            <div className="page">
                <h1 className="page-title">仪表盘</h1>
                <div className="error-card">
                    <h3>未登录</h3>
                    <p>{error}</p>
                    <p className="hint">请登录 Agnes 账号以使用服务。</p>
                    <div className="btn-group">
                        <button className="btn btn-primary" onClick={onLogin} disabled={loginInProgress}>
                            {loginInProgress ? '浏览器登录中...' : '浏览器登录'}
                        </button>
                        {loginInProgress && <button className="btn btn-secondary" onClick={onCancelLogin}>取消</button>}
                        <button className="btn btn-secondary" onClick={onRetry}>重试</button>
                    </div>
                </div>
            </div>
        );
    }

    const checkSummary = checks ? {
        pass: checks.filter(c => c.status === 'pass').length,
        fail: checks.filter(c => c.status === 'fail').length,
        warn: checks.filter(c => c.status === 'warn').length,
    } : null;

    const initial = (session?.username || session?.email || '?').charAt(0);
    const providerText = accountMeta.provider ? (providerLabel[accountMeta.provider] || accountMeta.provider) : '';

    const statTile = (icon: ReactElement, iconClass: string, label: string, value: string, foot?: ReactElement) => (
        <div className="stat-tile">
            <div className="stat-tile-top">
                <span className={`stat-icon ${iconClass}`}>{icon}</span>
            </div>
            <div className="stat-label">{label}</div>
            <div className="stat-value sm">{value}</div>
            {foot && <div className="stat-foot">{foot}</div>}
        </div>
    );

    return (
        <div className="page">
            <div className="page-header">
                <h1 className="page-title">仪表盘</h1>
                <div className="page-actions">
                    <button className="btn btn-secondary" onClick={runChecks} disabled={checking}>
                        {checking ? '检测中...' : '运行诊断'}
                    </button>
                    <button className="btn btn-secondary" onClick={onRetry}>刷新</button>
                    <button className="btn btn-danger" onClick={onLogout}>退出登录</button>
                </div>
            </div>

            {/* Hero greeting */}
            <div className="hero">
                <div className="hero-avatar">{initial}</div>
                <div className="hero-body">
                    <div className="hero-greeting">{greeting()}，欢迎回来</div>
                    <div className="hero-name">
                        {session?.username || '未命名用户'}
                        {providerText && <span className="badge badge-violet">{providerText}</span>}
                        <span className="badge badge-ok"><span className="badge-dot" />已连接</span>
                    </div>
                    <div className="hero-sub">{session?.email || '—'}</div>
                </div>
                <div className="hero-meta">
                    <div className="hero-meta-item">
                        <div className="hero-meta-label">号池账号</div>
                        <div className="hero-meta-value">{accountMeta.count || 1}</div>
                    </div>
                    <div className="hero-meta-item">
                        <div className="hero-meta-label">可用模型</div>
                        <div className="hero-meta-value">{modelCount ?? '—'}</div>
                    </div>
                </div>
            </div>

            {/* Stat tiles */}
            <div className="stat-grid">
                {statTile(ic.user, 'i-blue', '当前账号', session?.username || '-',
                    <span title={session?.userId}>ID {session?.userId ? session.userId.slice(0, 10) + '…' : '-'}</span>)}
                {statTile(ic.signal, 'i-green', '服务状态', '在线',
                    <span className="badge badge-ok" style={{ padding: '2px 7px' }}><span className="badge-dot" />API 正常</span>)}
                {statTile(ic.layers, 'i-violet', '可用模型', modelCount !== null ? `${modelCount} 个` : '—',
                    <span>含会员专享模型</span>)}
                {statTile(ic.server, 'i-amber', '本地代理',
                    proxy ? (proxy.enabled ? '已启用' : '未启用') : '—',
                    proxy?.enabled
                        ? <span className="badge badge-info" style={{ padding: '2px 7px' }}>:{proxy.port}</span>
                        : <span>可在设置中开启</span>)}
            </div>

            {/* Connection info panel */}
            <div className="panel">
                <div className="panel-head">
                    <span className="panel-head-icon">{ic.link}</span>
                    <span className="panel-head-title">连接信息</span>
                    <span className="panel-head-spacer" />
                    <span className="badge badge-neutral">OpenAI 兼容</span>
                </div>
                <div className="panel-body">
                    <div className="copy-row" style={{ marginBottom: 10 }}>
                        <span className="field-label">API URL</span>
                        <span className="field-value">{apiUrl || session?.apiBaseUrl || '-'}</span>
                        <button
                            className={`btn-copy ${copiedField === 'dashUrl' ? 'copied' : ''}`}
                            onClick={() => copy(apiUrl || session?.apiBaseUrl || '', 'dashUrl')}
                        >
                            {copiedField === 'dashUrl' ? '已复制' : '复制'}
                        </button>
                    </div>
                    <div className="copy-row">
                        <span className="field-label">API Key</span>
                        <span className="field-value" style={{ fontSize: 11 }}>{maskedToken || '(未获取)'}</span>
                        <button
                            className={`btn-copy ${copiedField === 'dashToken' ? 'copied' : ''}`}
                            onClick={() => copy(apiToken, 'dashToken')}
                        >
                            {copiedField === 'dashToken' ? '已复制' : '复制'}
                        </button>
                    </div>
                </div>
            </div>

            <CreditsBalance session={session} />

            {checkSummary && (
                <div className="section">
                    <div className="section-title-row">
                        {ic.check}
                        <h2 className="section-title">诊断结果</h2>
                    </div>
                    <div className="summary-bar">
                        <div className="summary-chip ok">
                            <span className="sc-dot ok" />
                            <div><div className="sc-num">{checkSummary.pass}</div><div className="sc-label">通过</div></div>
                        </div>
                        <div className="summary-chip warn">
                            <span className="sc-dot warn" />
                            <div><div className="sc-num">{checkSummary.warn}</div><div className="sc-label">警告</div></div>
                        </div>
                        <div className="summary-chip fail">
                            <span className="sc-dot fail" />
                            <div><div className="sc-num">{checkSummary.fail}</div><div className="sc-label">失败</div></div>
                        </div>
                    </div>
                    <div className="checks-list">
                        {checks!.map((c, i) => (
                            <div key={i} className={`check-item check-${c.status}`}>
                                <span className="check-icon">
                                    {c.status === 'pass' ? '✓' : c.status === 'fail' ? '✗' : '⚠'}
                                </span>
                                <div className="check-body">
                                    <div className="check-name">{c.name}</div>
                                    <div className="check-message">{c.message}</div>
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            )}

            <div className="section">
                <h2 className="section-title">快速操作</h2>
                <div className="quick-actions">
                    <button className="btn btn-primary" onClick={() => onNavigate?.('chat')}>开始聊天</button>
                    <button className="btn btn-secondary" onClick={() => onNavigate?.('accounts')}>号池管理</button>
                    <button className="btn btn-secondary" onClick={() => onNavigate?.('settings')}>设置</button>
                </div>
            </div>
        </div>
    );
}
