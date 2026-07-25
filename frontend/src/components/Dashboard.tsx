import { main } from '../../wailsjs/go/models';
import { RefreshSession, RunDiagnostics } from '../../wailsjs/go/main/App';
import { useState } from 'react';

interface Props {
    session: main.SessionInfo | null;
    loading: boolean;
    error: string;
    onRetry: () => void;
}

interface CheckResult {
    name: string;
    status: string;
    message: string;
}

export default function Dashboard({ session, loading, error, onRetry }: Props) {
    const [checks, setChecks] = useState<CheckResult[] | null>(null);
    const [checking, setChecking] = useState(false);

    async function runChecks() {
        setChecking(true);
        try {
            const results: CheckResult[] = await RunDiagnostics('');
            setChecks(results);
        } catch (e: any) {
            setChecks([{ name: '诊断失败', status: 'fail', message: e.message }]);
        } finally {
            setChecking(false);
        }
    }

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
                </div>
            </div>

            <div className="cards-grid">
                <div className="card">
                    <div className="card-label">账号</div>
                    <div className="card-value">{session?.username || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">邮箱</div>
                    <div className="card-value">{session?.email || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">API 地址</div>
                    <div className="card-value card-value-sm">{session?.apiBaseUrl || '-'}</div>
                </div>
                <div className="card">
                    <div className="card-label">状态</div>
                    <div className="card-value status-ok">已连接</div>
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
                    <button className="btn btn-primary" onClick={() => window.location.href = '#/chat'}>开始聊天</button>
                    <button className="btn btn-secondary" onClick={() => window.location.href = '#/settings'}>设置</button>
                </div>
            </div>
        </div>
    );
}
