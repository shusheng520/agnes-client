import { useState, useEffect } from 'react';
import { GetSettings, UpdateSettings, SelectDirectory, RefreshSession } from '../../wailsjs/go/main/App';

export default function SettingsPage() {
    const [settings, setSettings] = useState<any>(null);
    const [saving, setSaving] = useState(false);
    const [message, setMessage] = useState('');

    useEffect(() => {
        load();
    }, []);

    async function load() {
        const s = await GetSettings();
        setSettings(s);
    }

    async function save() {
        setSaving(true);
        setMessage('');
        try {
            await UpdateSettings(settings);
            setMessage('设置已保存');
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

    if (!settings) return <div className="page"><p>加载中...</p></div>;

    return (
        <div className="page">
            <h1 className="page-title">设置</h1>

            <div className="section">
                <h2 className="section-title">AgnesCode 路径</h2>
                <div className="path-selector">
                    <input
                        type="text"
                        value={settings.customAgnesPath}
                        onChange={e => setSettings((prev: any) => ({ ...prev, customAgnesPath: e.target.value }))}
                        placeholder="留空则使用默认路径"
                    />
                    <button className="btn btn-secondary" onClick={browsePath}>浏览</button>
                </div>
            </div>

            <div className="section">
                <h2 className="section-title">反向代理</h2>
                <div className="setting-row">
                    <label className="toggle-label">
                        <span>启用本地代理</span>
                        <input
                            type="checkbox"
                            checked={settings.proxyEnabled}
                            onChange={e => setSettings((prev: any) => ({ ...prev, proxyEnabled: e.target.checked }))}
                        />
                        <span className="toggle-switch" />
                    </label>
                </div>
                {settings.proxyEnabled && (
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
                )}
            </div>

            <div className="section">
                <h2 className="section-title">主题</h2>
                <div className="setting-row">
                    <label>当前主题</label>
                    <select
                        value={settings.theme}
                        onChange={e => setSettings((prev: any) => ({ ...prev, theme: e.target.value }))}
                    >
                        <option value="light">浅色</option>
                    </select>
                </div>
            </div>

            <div className="section">
                <h2 className="section-title">语言</h2>
                <div className="setting-row">
                    <label>界面语言</label>
                    <select
                        value={settings.language}
                        onChange={e => setSettings((prev: any) => ({ ...prev, language: e.target.value }))}
                    >
                        <option value="zh">中文</option>
                    </select>
                </div>
            </div>

            {message && <div className="setting-message">{message}</div>}

            <div className="section">
                <button className="btn btn-primary" onClick={save} disabled={saving}>
                    {saving ? '保存中...' : '保存设置'}
                </button>
            </div>
        </div>
    );
}
