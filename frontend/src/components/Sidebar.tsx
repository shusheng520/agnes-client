import { Page } from '../App';
import { main } from '../../wailsjs/go/models';

interface Props {
    currentPage: Page;
    onNavigate: (page: Page) => void;
    session: main.SessionInfo | null;
    loading: boolean;
}

const navItems: { page: Page; label: string; icon: string }[] = [
    { page: 'dashboard', label: '仪表盘', icon: '📊' },
    { page: 'chat', label: '聊天', icon: '💬' },
    { page: 'diagnostics', label: '诊断', icon: '🔧' },
    { page: 'logs', label: '日志', icon: '📋' },
    { page: 'settings', label: '设置', icon: '⚙️' },
];

export default function Sidebar({ currentPage, onNavigate, session, loading }: Props) {
    return (
        <aside className="sidebar">
            <div className="sidebar-header">
                <div className="sidebar-logo">Agnes Client</div>
                <div className="sidebar-subtitle">桌面客户端</div>
            </div>
            <nav className="sidebar-nav">
                {navItems.map(item => (
                    <button
                        key={item.page}
                        className={`nav-item ${currentPage === item.page ? 'active' : ''}`}
                        onClick={() => onNavigate(item.page)}
                    >
                        <span className="nav-icon">{item.icon}</span>
                        <span className="nav-label">{item.label}</span>
                    </button>
                ))}
            </nav>
            <div className="sidebar-footer">
                <div className={`status-indicator ${loading ? 'loading' : session ? 'connected' : 'disconnected'}`} />
                <span className="status-text">
                    {loading ? '连接中...' : session ? session.username : '未连接'}
                </span>
            </div>
        </aside>
    );
}
