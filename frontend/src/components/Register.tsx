import { register, settings } from '../../wailsjs/go/models';
import { useState, useEffect, useCallback, useRef } from 'react';
import {
    AutoRegister, CancelAutoRegister,
    GetSettings, UpdateSettings,
} from '../../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

interface LogEntry {
    time: string;
    message: string;
    level: 'info' | 'error' | 'success';
}

// 邮箱提供商元数据
interface ProviderMeta {
    id: string;
    label: string;
    needConfig: boolean;
    configFields: ConfigField[];
}

interface ConfigField {
    key: string;
    label: string;
    placeholder: string;
    password?: boolean;
}

const PROVIDERS: ProviderMeta[] = [
    { id: 'catchmail', label: 'catchmail.io（免费，无需配置）', needConfig: false, configFields: [] },
    { id: 'duckmail', label: 'DuckMail / Mail.tm', needConfig: true, configFields: [
        { key: 'api_base', label: 'API 地址', placeholder: 'https://api.duckmail.sbs' },
        { key: 'api_key', label: 'API Key', placeholder: '可选，私有域需要', password: true },
    ]},
    { id: 'cloudflare', label: 'Cloudflare Worker 临时邮箱', needConfig: true, configFields: [
        { key: 'api_base', label: 'Worker 地址', placeholder: 'https://cf-mail.example.com' },
        { key: 'api_key', label: 'API Key', placeholder: '可选' },
        { key: 'auth_mode', label: '鉴权模式', placeholder: 'none / bearer / x-api-key / x-admin-auth' },
        { key: 'custom_auth', label: '自定义密码', placeholder: '可选，PASSWORDS' },
        { key: 'default_domain', label: '默认域名', placeholder: '可选，留空自动选' },
    ]},
    { id: 'cloudmail', label: 'CloudMail（maillab）', needConfig: true, configFields: [
        { key: 'url', label: '服务地址', placeholder: 'https://mail.example.com' },
        { key: 'admin_email', label: '管理员邮箱', placeholder: 'admin@example.com' },
        { key: 'admin_password', label: '管理员密码', placeholder: '', password: true },
        { key: 'domains', label: '可用域名', placeholder: '域1.com,域2.com' },
    ]},
    { id: 'mailnest', label: 'MailNest 迈巢（付费）', needConfig: true, configFields: [
        { key: 'api_key', label: 'API Key', placeholder: '必填', password: true },
        { key: 'project_code', label: '项目代码', placeholder: '默认 x-ai001' },
    ]},
    { id: 'yyds', label: 'YYDS 临时邮箱', needConfig: true, configFields: [
        { key: 'api_key', label: 'API Key', placeholder: '与 JWT 二选一', password: true },
        { key: 'jwt', label: 'JWT Token', placeholder: '与 API Key 二选一', password: true },
        { key: 'default_domain', label: '固定域名', placeholder: '可选，留空自动选' },
    ]},
];

const DEFAULT_PROVIDER = 'catchmail';

export default function RegisterPage() {
    // 注册控制
    const [registerCount, setRegisterCount] = useState(3);
    const [concurrency, setConcurrency] = useState(1);
    const [registerRunning, setRegisterRunning] = useState(false);
    const [registerProgress, setRegisterProgress] = useState<{
        current: number; total: number; step: string;
        email?: string; message?: string; error?: string;
    } | null>(null);
    const [registerResults, setRegisterResults] = useState<register.Result[]>([]);

    // 邮箱提供商配置
    const [emailProvider, setEmailProvider] = useState(DEFAULT_PROVIDER);
    const [emailProviderConfig, setEmailProviderConfig] = useState<Record<string, string>>({});

    // 代理配置（同步到全局设置）
    const [proxyPort, setProxyPort] = useState(58968);
    const [proxyEnabled, setProxyEnabled] = useState(false);
    const proxyTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

    // 专用日志
    const [registerLogs, setRegisterLogs] = useState<LogEntry[]>([]);
    const logEndRef = useRef<HTMLDivElement>(null);

    const addLog = useCallback((message: string, level: LogEntry['level']) => {
        const time = new Date().toLocaleTimeString();
        setRegisterLogs(prev => [...prev.slice(-499), { time, message, level }]);
    }, []);

    // 当前选中的 provider meta
    const currentProvider = PROVIDERS.find(p => p.id === emailProvider) || PROVIDERS[0];

    // 加载设置
    useEffect(() => {
        GetSettings().then(s => {
            setProxyPort(s.proxyPort);
            setProxyEnabled(s.proxyEnabled);
            if (s.emailProvider) {
                setEmailProvider(s.emailProvider);
            }
            if (s.emailProviderConfig) {
                setEmailProviderConfig(s.emailProviderConfig);
            }
        }).catch(() => {});
    }, []);

    // 保存邮箱提供商设置
    const saveEmailProvider = useCallback(async (provider: string, config: Record<string, string>) => {
        try {
            const s = await GetSettings();
            s.emailProvider = provider;
            s.emailProviderConfig = config;
            await UpdateSettings(s);
        } catch {}
    }, []);

    const handleProviderChange = useCallback(async (id: string) => {
        setEmailProvider(id);
        // 切换 provider 时保留已有配置中当前 provider 相关的
        setEmailProviderConfig(prev => {
            const meta = PROVIDERS.find(p => p.id === id);
            const relevant: Record<string, string> = {};
            if (meta) {
                for (const f of meta.configFields) {
                    if (prev[f.key]) {
                        relevant[f.key] = prev[f.key];
                    }
                }
            }
            saveEmailProvider(id, relevant);
            return relevant;
        });
    }, [saveEmailProvider]);

    const handleConfigChange = useCallback(async (key: string, value: string) => {
        const updated = { ...emailProviderConfig, [key]: value };
        setEmailProviderConfig(updated);
        try {
            const s = await GetSettings();
            s.emailProvider = emailProvider;
            s.emailProviderConfig = updated;
            await UpdateSettings(s);
        } catch {}
    }, [emailProvider, emailProviderConfig]);

    // 代理端口变更 → 自动保存到设置（防抖）
    const saveProxyPort = useCallback((port: number) => {
        if (proxyTimer.current) clearTimeout(proxyTimer.current);
        proxyTimer.current = setTimeout(async () => {
            try {
                const s = await GetSettings();
                s.proxyPort = port;
                await UpdateSettings(s);
            } catch {}
        }, 800);
    }, []);

    const handleProxyPortChange = useCallback((val: number) => {
        const port = Math.min(65535, Math.max(1024, val || 58968));
        setProxyPort(port);
        saveProxyPort(port);
    }, [saveProxyPort]);

    const handleProxyToggle = useCallback(async () => {
        const next = !proxyEnabled;
        setProxyEnabled(next);
        try {
            const s = await GetSettings();
            s.proxyEnabled = next;
            await UpdateSettings(s);
        } catch {}
    }, [proxyEnabled]);

    // 自动滚动日志
    useEffect(() => {
        logEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [registerLogs]);

    // 事件监听
    useEffect(() => {
        const progressHandler = (p: any) => {
            setRegisterProgress(p);
            if (p.step === 'failed' || p.error) {
                addLog(`${p.email}: ${p.error}`, 'error');
            } else if (p.step === 'done') {
                addLog(p.message || `[${p.current}/${p.total}] 完成`, 'success');
            } else {
                const msg = p.step === 'code_wait'
                    ? '等待验证码...'
                    : p.message || p.step;
                addLog(`[${p.current}/${p.total}] ${msg}`, 'info');
            }
        };
        const doneHandler = (data: any) => {
            setRegisterRunning(false);
            setRegisterProgress(null);
            setRegisterResults(data.results || []);
            addLog(`注册完成: ${data.successCount}/${data.totalCount} 成功`, 'success');
        };
        EventsOn('auto-register-progress', progressHandler);
        EventsOn('auto-register-done', doneHandler);
        return () => {
            EventsOff('auto-register-progress');
            EventsOff('auto-register-done');
        };
    }, [addLog]);

    const handleStart = useCallback(async () => {
        // 注册前先保存当前 provider 配置
        try {
            const s = await GetSettings();
            s.emailProvider = emailProvider;
            s.emailProviderConfig = emailProviderConfig;
            await UpdateSettings(s);
        } catch {}
        setRegisterRunning(true);
        setRegisterResults([]);
        setRegisterLogs([]);
        setRegisterProgress({ current: 0, total: registerCount, step: 'starting', message: '初始化...' });
        addLog(`开始批量注册 ${registerCount} 个账号（${currentProvider.label}）...`, 'info');
        try {
            await AutoRegister(registerCount);
        } catch (e: any) {
            setRegisterRunning(false);
            setRegisterProgress(null);
            addLog(`注册异常: ${e.message || e}`, 'error');
        }
    }, [registerCount, emailProvider, emailProviderConfig, currentProvider.label, addLog]);

    const handleCancel = useCallback(async () => {
        await CancelAutoRegister();
        setRegisterRunning(false);
        setRegisterProgress(null);
        addLog('注册已手动取消', 'error');
    }, [addLog]);

    const clearLogs = useCallback(() => {
        setRegisterLogs([]);
    }, []);

    const clearResults = useCallback(() => {
        setRegisterResults([]);
    }, []);

    const successCount = registerResults.filter(r => r.success).length;

    return (
        <div className="page">
            <h1 className="page-title">注册</h1>

            {/* ======== 控制面板 ======== */}
            <div className="section-title-row">
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2"
                    strokeLinecap="round" strokeLinejoin="round">
                    <rect x="3" y="3" width="18" height="18" rx="2" ry="2" />
                    <line x1="3" y1="9" x2="21" y2="9" />
                    <line x1="9" y1="21" x2="9" y2="9" />
                </svg>
                <span className="section-title">控制面板</span>
            </div>
            <div className="glass-card register-control-card">
                <div className="register-control-grid">
                    {/* 注册数量 */}
                    <div className="register-field">
                        <label className="register-field-label">注册数量</label>
                        <input type="number" className="input-number register-field-input"
                            min={1} max={50} value={registerCount}
                            onChange={e => setRegisterCount(Math.min(50, Math.max(1, parseInt(e.target.value) || 1)))}
                            disabled={registerRunning} />
                    </div>

                    {/* 并发数 */}
                    <div className="register-field">
                        <label className="register-field-label">并发数</label>
                        <input type="number" className="input-number register-field-input"
                            min={1} max={10} value={concurrency}
                            onChange={e => setConcurrency(Math.min(10, Math.max(1, parseInt(e.target.value) || 1)))}
                            disabled={registerRunning} />
                        <span className="register-field-hint">当前后端仅支持串行，&gt;1 预留</span>
                    </div>

                    {/* 邮箱服务 */}
                    <div className="register-field">
                        <label className="register-field-label">邮箱服务</label>
                        <select className="register-field-select"
                            value={emailProvider}
                            onChange={e => handleProviderChange(e.target.value)}
                            disabled={registerRunning}>
                            {PROVIDERS.map(p => (
                                <option key={p.id} value={p.id}>{p.label}</option>
                            ))}
                        </select>
                    </div>

                    {/* 代理端口 */}
                    <div className="register-field">
                        <label className="register-field-label">代理端口</label>
                        <input type="number" className="input-number register-field-input"
                            min={1024} max={65535} value={proxyPort}
                            onChange={e => handleProxyPortChange(parseInt(e.target.value) || 58968)} />
                        <span className="register-field-hint">本地代理端口（自动保存）</span>
                    </div>

                    {/* 代理开关 */}
                    <div className="register-field register-field-toggle">
                        <label className="toggle-label">
                            <span>启用代理</span>
                            <input type="checkbox" checked={proxyEnabled} onChange={handleProxyToggle} />
                            <span className="toggle-switch" />
                        </label>
                        <span className={`badge ${proxyEnabled ? 'badge-ok' : 'badge-neutral'}`}>
                            <span className="badge-dot" />{proxyEnabled ? '运行中' : '已停止'}
                        </span>
                    </div>
                </div>

                {/* 邮箱提供商配置（需要配置的才显示） */}
                {currentProvider.needConfig && (
                    <div className="register-provider-config">
                        <div className="register-provider-config-title">
                            配置 {currentProvider.label}
                        </div>
                        <div className="register-provider-config-grid">
                            {currentProvider.configFields.map(field => (
                                <div key={field.key} className="register-field">
                                    <label className="register-field-label">{field.label}</label>
                                    {field.password ? (
                                        <input type="password" className="register-field-input"
                                            placeholder={field.placeholder}
                                            value={emailProviderConfig[field.key] || ''}
                                            onChange={e => handleConfigChange(field.key, e.target.value)}
                                            disabled={registerRunning} />
                                    ) : (
                                        <input type="text" className="register-field-input"
                                            placeholder={field.placeholder}
                                            value={emailProviderConfig[field.key] || ''}
                                            onChange={e => handleConfigChange(field.key, e.target.value)}
                                            disabled={registerRunning} />
                                    )}
                                </div>
                            ))}
                        </div>
                    </div>
                )}

                {/* 操作按钮 */}
                <div className="register-actions">
                    {registerRunning ? (
                        <button className="btn btn-danger" onClick={handleCancel}>
                            取消注册
                        </button>
                    ) : (
                        <button className="btn btn-primary" onClick={handleStart}>
                            开始注册
                        </button>
                    )}
                </div>

                {/* 进度条 */}
                {registerProgress && registerProgress.total > 0 && (
                    <div className="register-progress-section">
                        <div className="register-progress-bar-wrap">
                            <div className="register-progress-bar"
                                style={{ width: `${((registerProgress.current || 0) / registerProgress.total) * 100}%` }} />
                        </div>
                        <div className="register-progress-text">
                            {registerProgress.step === 'cancelled' ? (
                                <span className="register-cancelled">已取消</span>
                            ) : registerProgress.step === 'failed' ? (
                                <span className="register-error-text">
                                    [{registerProgress.current}/{registerProgress.total}] {registerProgress.email}: {registerProgress.error}
                                </span>
                            ) : registerProgress.step === 'done' ? (
                                <span className="register-success-text">
                                    [{registerProgress.current}/{registerProgress.total}] {registerProgress.message}
                                </span>
                            ) : (
                                <span>
                                    [{registerProgress.current}/{registerProgress.total}] {registerProgress.step === 'code_wait' ? '等待验证码...' : registerProgress.message}
                                </span>
                            )}
                        </div>
                    </div>
                )}
            </div>

            {/* ======== 注册日志 ======== */}
            <div className="section-title-row" style={{ marginTop: 24 }}>
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2"
                    strokeLinecap="round" strokeLinejoin="round">
                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
                    <polyline points="14 2 14 8 20 8" />
                    <line x1="16" y1="13" x2="8" y2="13" />
                    <line x1="16" y1="17" x2="8" y2="17" />
                </svg>
                <span className="section-title">注册日志</span>
                <button className="btn btn-ghost btn-sm" onClick={clearLogs}
                    style={{ marginLeft: 'auto' }} disabled={registerLogs.length === 0}>
                    清空
                </button>
            </div>
            <div className="glass-card register-log-panel">
                {registerLogs.length === 0 ? (
                    <div className="register-log-empty">暂无日志，点击"开始注册"启动自动注册流程</div>
                ) : (
                    <div className="register-log-list">
                        {registerLogs.map((entry, i) => (
                            <div key={i} className={`register-log-item log-${entry.level}`}>
                                <span className="register-log-time">{entry.time}</span>
                                <span className="register-log-msg">{entry.message}</span>
                            </div>
                        ))}
                        <div ref={logEndRef} />
                    </div>
                )}
            </div>

            {/* ======== 结果面板 ======== */}
            {registerResults.length > 0 && (
                <>
                    <div className="section-title-row" style={{ marginTop: 24 }}>
                        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2"
                            strokeLinecap="round" strokeLinejoin="round">
                            <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" />
                            <polyline points="22 4 12 14.01 9 11.01" />
                        </svg>
                        <span className="section-title">注册结果</span>
                        <button className="btn btn-ghost btn-sm" onClick={clearResults}
                            style={{ marginLeft: 'auto' }}>
                            清空
                        </button>
                    </div>
                    <div className="glass-card register-panel">
                        <div className="register-results-summary">
                            {successCount}/{registerResults.length} 个账号注册成功
                        </div>
                        <div className="register-results-list">
                            {registerResults.map((r, i) => (
                                <div key={i} className={`register-result-item ${r.success ? 'result-ok' : 'result-fail'}`}>
                                    <span className="result-icon">{r.success ? '✓' : '✗'}</span>
                                    <span className="result-email">{r.email}</span>
                                    {r.success && <span className="result-user">{r.username || '(无用户名)'}</span>}
                                    {!r.success && <span className="result-error-msg">{r.error}</span>}
                                    {r.success && <span className="result-status">已入库</span>}
                                </div>
                            ))}
                        </div>
                    </div>
                </>
            )}
        </div>
    );
}
