import { main } from '../../wailsjs/go/models';
import { RefreshSession, RunDiagnostics, GetApiUrl, GetApiToken } from '../../wailsjs/go/main/App';
import { useState, useEffect } from 'react';

interface Props {
    session: main.SessionInfo | null;
    loading: boolean;
    error: string;
    onRetry: () => void;
    onNavigate?: (page: string) => void;
}

export default function Dashboard({ session, loading, error, onRetry, onNavigate }: Props) {
    const [checks, setChecks] = useState<any[] | null>(null);
    const [checking, setChecking] = useState(false);
    const [apiUrl, setApiUrl] = useState('');
    const [apiToken, setApiToken] = useState('');
    const [copiedField, setCopiedField] = useState('');

    useEffect(() => {
        if (session) {
            GetApiUrl().then(setApiUrl).catch(() => {});
            GetApiToken().then(setApiToken).catch(() => {});
        }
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

    if (error) {
        return (
            <div className="page">
                <h1 className="page-title">仪表盘</h1>
                <div className="error-card">
                    <h3>连接失败</h3>
                    <p>{error}</p>
                    <p className="hint">请确保已安装 AgnesCode 并至少登录一次。</p>
                    <button className="btn btn-primary" onClick={onRetry}>重试</button>
                </div>
            </div>
        );
    }

    return (
        <div className="page">
            <div className="page-header">
                <h1 className="page-title">仪表盘</h1>
                <div className="page-actions">
                    <button className="btn btn-secondary" onClick={runChecks} disabled={checking}>
                        {checking ? '检测中...' : '运行诊断'}
                    </button>
                    <button className="btn btn-secondary" onClick={onRetry}>刷新</button>
                </div>
            </div>

            <div className="cards-grid">
                <div className="card">
                    <div className="card-label">账号</div>
                    <div className="card-value">{session?.username || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">邮箱</div>
                    <div className="card-value card-value-sm">{session?.email || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">用户 ID</div>
                    <div className="card-value card-value-sm">{session?.userId || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">状态</div>
                    <div className="card-value status-ok">已连接</div>
                </div>
            </div>

            <div className="setting-section" style={{ marginBottom: 16 }}>
                <div className="setting-section-title">连接信息</div>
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

            {checks && (
                <div className="section">
                    <h2 className="section-title">诊断结果</h2>
                    <div className="checks-list">
                        {checks.map((c, i) => (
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
                    <button className="btn btn-secondary" onClick={() => onNavigate?.('settings')}>设置</button>
                </div>
            </div>
        </div>
    );
}
