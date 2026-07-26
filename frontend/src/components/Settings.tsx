import { useState, useEffect } from 'react';
import { GetSettings, UpdateSettings, SelectDirectory, GetProxyUrl, GetApiUrl, GetApiToken } from '../../wailsjs/go/main/App';

export default function SettingsPage() {
    const [settings, setSettings] = useState<any>(null);
    const [saving, setSaving] = useState(false);
    const [message, setMessage] = useState('');
    const [proxyUrl, setProxyUrl] = useState('');
    const [apiUrl, setApiUrl] = useState('');
    const [apiToken, setApiToken] = useState('');
    const [copiedField, setCopiedField] = useState('');

    useEffect(() => { load(); }, []);

    async function load() {
        const s = await GetSettings();
        setSettings(s);
        const pu = await GetProxyUrl();
        setProxyUrl(pu);
        const au = await GetApiUrl();
        setApiUrl(au);
        const tok = await GetApiToken();
        setApiToken(tok);
    }

    async function save() {
        setSaving(true);
        setMessage('');
        try {
            await UpdateSettings(settings);
            setMessage('设置已保存');
            const pu = await GetProxyUrl();
            setProxyUrl(pu);
        } catch (e: any) {
            setMessage('保存失败: ' + e.message);
        } finally {
            setSaving(false);
        }
    }

    async function browsePath() {
        const dir = await SelectDirectory();
        if (dir) {
            setSettings((prev: any) => ({ ...prev, customAgnesPath: dir }));
        }
    }

    async function copy(text: string, field: string) {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedField(field);
            setTimeout(() => setCopiedField(''), 2000);
        } catch { }
    }

    if (!settings) return <div className="page"><p>加载中...</p></div>;

    const maskedToken = apiToken
        ? apiToken.substring(0, 20) + '...' + apiToken.substring(apiToken.length - 8)
        : '(未获取)';

    return (
        <div className="page">
            <h1 className="page-title">设置</h1>

            <div className="setting-section">
                <div className="setting-section-title">AgnesCode 路径</div>
                <div className="path-selector">
                    <input
                        type="text"
                        value={settings.customAgnesPath}
                        onChange={e => setSettings((prev: any) => ({ ...prev, customAgnesPath: e.target.value }))}
                        placeholder="留空则使用默认路径 %APPDATA%\AgnesCode"
                    />
                    <button className="btn btn-secondary" onClick={browsePath}>浏览</button>
                </div>
            </div>

            <div className="setting-section">
                <div className="setting-section-title">API 连接信息</div>
                <div className="copy-row" style={{ marginBottom: 10 }}>
                    <span className="field-label">API URL</span>
                    <span className="field-value">{apiUrl || '(未获取)'}</span>
                    <button
                        className={`btn-copy ${copiedField === 'apiUrl' ? 'copied' : ''}`}
                        onClick={() => copy(apiUrl, 'apiUrl')}
                    >
                        {copiedField === 'apiUrl' ? '已复制' : '复制'}
                    </button>
                </div>
                <div className="copy-row">
                    <span className="field-label">API Key</span>
                    <span className="field-value" style={{ fontSize: 11 }}>{maskedToken}</span>
                    <button
                        className={`btn-copy ${copiedField === 'apiToken' ? 'copied' : ''}`}
                        onClick={() => copy(apiToken, 'apiToken')}
                    >
                        {copiedField === 'apiToken' ? '已复制' : '复制'}
                    </button>
                </div>
                <div className="setting-description" style={{ marginLeft: 0, marginTop: 8 }}>
                    用于 OpenAI 兼容客户端的连接信息。API Key 为自动提取的会话令牌。
                </div>
            </div>

            <div className="setting-section">
                <div className="setting-section-title" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <span>本地代理</span>
                    <span className={`badge ${settings.proxyEnabled ? 'badge-ok' : 'badge-neutral'}`}>
                        <span className="badge-dot" />{settings.proxyEnabled ? '运行中' : '已停止'}
                    </span>
                </div>
                <div className="setting-row">
                    <label className="toggle-label">
                        <span>启用代理</span>
                        <input
                            type="checkbox"
                            checked={settings.proxyEnabled}
                            onChange={e => setSettings((prev: any) => ({ ...prev, proxyEnabled: e.target.checked }))}
                        />
                        <span className="toggle-switch" />
                    </label>
                </div>
                {settings.proxyEnabled && (
                    <>
                        <div className="setting-row">
                            <label>代理端口</label>
                            <input
                                type="number"
                                className="input-number"
                                value={settings.proxyPort}
                                onChange={e => setSettings((prev: any) => ({ ...prev, proxyPort: parseInt(e.target.value) || 58968 }))}
                                min={1024}
                                max={65535}
                            />
                        </div>
                        <div className="copy-row" style={{ marginTop: 8 }}>
                            <span className="field-label">转发 URL</span>
                            <span className="field-value">{proxyUrl}</span>
                            <button
                                className={`btn-copy ${copiedField === 'proxyUrl' ? 'copied' : ''}`}
                                onClick={() => copy(proxyUrl, 'proxyUrl')}
                            >
                                {copiedField === 'proxyUrl' ? '已复制' : '复制'}
                            </button>
                        </div>
                        <div className="setting-description">
                            启用后，其他 OpenAI 兼容客户端可连接到此地址，并复用当前会话令牌。
                        </div>
                    </>
                )}
            </div>

            <div className="setting-section">
                <div className="setting-section-title">界面</div>
                <div className="setting-row">
                    <label>主题</label>
                    <select
                        value={settings.theme}
                        onChange={e => setSettings((prev: any) => ({ ...prev, theme: e.target.value }))}
                    >
                        <option value="light">浅色 (玻璃态)</option>
                    </select>
                </div>
                <div className="setting-row">
                    <label>语言</label>
                    <select
                        value={settings.language}
                        onChange={e => setSettings((prev: any) => ({ ...prev, language: e.target.value }))}
                    >
                        <option value="zh">中文</option>
                    </select>
                </div>
            </div>

            {message && <div className="setting-message">{message}</div>}

            <button className="btn btn-primary" onClick={save} disabled={saving}>
                {saving ? '保存中...' : '保存设置'}
            </button>
        </div>
    );
}
