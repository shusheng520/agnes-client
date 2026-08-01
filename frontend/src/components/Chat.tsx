import { useState, useEffect, useRef } from 'react';
import { ListModels, ChatStream, ListConversations, CreateConversation, SaveConversation, DeleteConversation, RenameConversation, TogglePinConversation } from '../../wailsjs/go/main/App';
import { conversation, main } from '../../wailsjs/go/models';

interface ImageAttachment {
    id: string;
    dataUrl: string;
    name: string;
}

interface Message {
    role: 'user' | 'assistant' | 'system' | 'typing';
    content: string;
    images?: string[];
}

let imgId = 0;
const SYSTEM_MSG = '你好！我是 Agnes Client，有什么可以帮你的？';

function readFileAsDataURL(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(reader.result as string);
        reader.onerror = reject;
        reader.readAsDataURL(file);
    });
}

function buildMessagesJson(text: string, images: ImageAttachment[]): string {
    if (images.length === 0) {
        return JSON.stringify([{ role: "user", content: text }]);
    }
    const parts: any[] = [];
    if (text) parts.push({ type: "text", text });
    for (const img of images) {
        parts.push({ type: "image_url", image_url: { url: img.dataUrl } });
    }
    return JSON.stringify([{ role: "user", content: parts }]);
}

function renderContent(content: string, images?: string[]) {
    return (
        <>
            {images && images.map((url, i) => (
                <img key={i} src={url} className="msg-image" alt="attached" />
            ))}
            {content && <div>{content}</div>}
        </>
    );
}

function messagesToConvMessages(msgs: Message[]): conversation.Message[] {
    return msgs.map(m => {
        const cm = new conversation.Message();
        cm.role = m.role;
        cm.content = m.content;
        return cm;
    });
}

export default function ChatPage() {
    const [models, setModels] = useState<main.ModelInfo[]>([]);
    const [modelsLoading, setModelsLoading] = useState(true);
    const [modelsError, setModelsError] = useState('');
    const [selectedModel, setSelectedModel] = useState('');
    const [messages, setMessages] = useState<Message[]>([
        { role: 'system', content: SYSTEM_MSG }
    ]);
    const [input, setInput] = useState('');
    const [sending, setSending] = useState(false);
    const [attachments, setAttachments] = useState<ImageAttachment[]>([]);
    const [copiedIdx, setCopiedIdx] = useState<number | null>(null);
    const chatRef = useRef<HTMLDivElement>(null);
    const inputRef = useRef<HTMLInputElement>(null);
    const fileRef = useRef<HTMLInputElement>(null);
    const abortRef = useRef(false);

    const [modelDropdownOpen, setModelDropdownOpen] = useState(false);
    const modelDropdownRef = useRef<HTMLDivElement>(null);

    // 对话列表状态
    const [conversations, setConversations] = useState<conversation.Conversation[]>([]);
    const [currentConvId, setCurrentConvId] = useState<string | null>(null);
    const [renamingId, setRenamingId] = useState<string | null>(null);
    const [renameValue, setRenameValue] = useState('');
    const [convError, setConvError] = useState('');

    const selectedDesc = models.find(m => m.id === selectedModel)?.description || '';
    const exchangeCount = messages.filter(m => m.role === 'assistant').length;

    // 加载对话列表
    function loadConversations() {
        ListConversations().then(list => {
            setConversations(list);
            setConvError('');
        }).catch((e: any) => {
            console.error('加载对话列表失败', e);
            setConvError('加载对话列表失败: ' + (e.message || e));
        });
    }

    // 初始化
    useEffect(() => {
        loadConversations();
        setModelsLoading(true);
        setModelsError('');
        ListModels().then(ms => {
            setModels(ms);
            if (ms.length > 0) setSelectedModel(ms[0].id);
        }).catch(e => {
            setModelsError(e?.message || '获取模型列表失败');
        }).finally(() => {
            setModelsLoading(false);
        });
    }, []);

    useEffect(() => {
        if (chatRef.current) {
            chatRef.current.scrollTop = chatRef.current.scrollHeight;
        }
    }, [messages]);

    // 点击外部关闭模型下拉
    useEffect(() => {
        function handleClick(e: MouseEvent) {
            if (modelDropdownRef.current && !modelDropdownRef.current.contains(e.target as Node)) {
                setModelDropdownOpen(false);
            }
        }
        document.addEventListener('mousedown', handleClick);
        return () => document.removeEventListener('mousedown', handleClick);
    }, []);

    useEffect(() => {
        const el = inputRef.current;
        if (!el) return;
        const handler = (e: ClipboardEvent) => {
            const items = e.clipboardData?.items;
            if (!items) return;
            for (const item of items) {
                if (item.type.startsWith('image/')) {
                    e.preventDefault();
                    const file = item.getAsFile();
                    if (file) addImage(file);
                    return;
                }
            }
        };
        el.addEventListener('paste', handler);
        return () => el.removeEventListener('paste', handler);
    }, []);

    function addImage(file: File) {
        readFileAsDataURL(file).then(dataUrl => {
            setAttachments(prev => [...prev, { id: String(++imgId), dataUrl, name: file.name }]);
        }).catch(() => {});
    }

    function removeImage(id: string) {
        setAttachments(prev => prev.filter(a => a.id !== id));
    }

    function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
        const files = e.target.files;
        if (!files) return;
        for (const f of files) {
            if (f.type.startsWith('image/')) addImage(f);
        }
        e.target.value = '';
    }

    // 持久化当前对话
    function persistCurrentConversation() {
        const id = currentConvId;
        if (!id) return;
        // 跳过纯系统消息
        const userOrAssistant = messages.filter(m => m.role !== 'system' && m.role !== 'typing');
        if (userOrAssistant.length === 0) return;

        const title = deriveTitle(messages);
        const msgs = messagesToConvMessages(messages);
        SaveConversation(id, title, JSON.stringify(msgs)).catch((e: any) => {
            console.error('保存对话失败', e);
            setConvError('保存对话失败: ' + (e.message || e));
        });
    }

    function deriveTitle(msgs: Message[]): string {
        const firstUser = msgs.find(m => m.role === 'user');
        if (firstUser && firstUser.content) {
            const t = firstUser.content.trim();
            return t.length > 40 ? t.substring(0, 40) + '...' : t;
        }
        return '新对话';
    }

    // 创建新对话
    async function newConversation() {
        // 先保存当前
        persistCurrentConversation();
        try {
            const conv = await CreateConversation();
            setCurrentConvId(conv.id);
            setMessages([{ role: 'system', content: SYSTEM_MSG }]);
            setAttachments([]);
            loadConversations();
        } catch (e: any) {
            console.error('创建对话失败', e);
        }
    }

    // 切换到指定对话
    async function switchConversation(convId: string) {
        if (convId === currentConvId) return;
        // 先保存当前
        persistCurrentConversation();
        // 加载目标
        try {
            const list = await ListConversations();
            const target = list.find(c => c.id === convId);
            if (target) {
                setCurrentConvId(target.id);
                const msgs: Message[] = target.messages.map(m => ({
                    role: m.role as any,
                    content: m.content,
                }));
                if (msgs.length === 0) {
                    msgs.push({ role: 'system', content: SYSTEM_MSG });
                }
                setMessages(msgs);
                setAttachments([]);
            }
        } catch (e: any) {
            console.error('加载对话失败', e);
        }
    }

    // 删除对话
    async function deleteConv(id: string, e: React.MouseEvent) {
        e.stopPropagation();
        try {
            await DeleteConversation(id);
            if (currentConvId === id) {
                setCurrentConvId(null);
                setMessages([{ role: 'system', content: SYSTEM_MSG }]);
                setAttachments([]);
            }
            loadConversations();
        } catch (err: any) {
            console.error('删除失败', err);
        }
    }

    // 切换置顶
    async function togglePin(id: string, e: React.MouseEvent) {
        e.stopPropagation();
        try {
            await TogglePinConversation(id);
            loadConversations();
        } catch (err: any) {
            console.error('置顶失败', err);
        }
    }

    // 开始重命名
    function startRename(id: string, title: string, e: React.MouseEvent) {
        e.stopPropagation();
        setRenamingId(id);
        setRenameValue(title);
    }

    async function submitRename(id: string) {
        if (!renameValue.trim()) {
            setRenamingId(null);
            return;
        }
        try {
            await RenameConversation(id, renameValue.trim());
            setRenamingId(null);
            loadConversations();
        } catch (err: any) {
            console.error('重命名失败', err);
        }
    }

    async function copyMsg(text: string, idx: number) {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedIdx(idx);
            setTimeout(() => setCopiedIdx(c => (c === idx ? null : c)), 2000);
        } catch {}
    }

    function clearConversation() {
        setMessages([{ role: 'system', content: SYSTEM_MSG }]);
        setAttachments([]);
    }

    async function sendMessage() {
        if ((!input.trim() && attachments.length === 0) || sending) return;
        const msg = input.trim();
        const imgs = attachments;

        // 如果没有当前对话，自动创建
        let convId = currentConvId;
        if (!convId) {
            try {
                const conv = await CreateConversation();
                convId = conv.id;
                setCurrentConvId(conv.id);
            } catch (e: any) {
                console.error('创建对话失败', e);
                setConvError('创建对话失败，本次对话将不会被保存: ' + (e.message || e));
            }
        }

        setInput('');
        setAttachments([]);
        setSending(true);
        abortRef.current = false;

        const userMsg: Message = { role: 'user', content: msg };
        if (imgs.length > 0) userMsg.images = imgs.map(a => a.dataUrl);
        setMessages(prev => [...prev, userMsg, { role: 'typing', content: '' }]);

        // 自动更新标题（首次用户消息后）
        const hasUserMsg = messages.some(m => m.role === 'user');
        if (convId && !hasUserMsg) {
            const title = msg.length > 40 ? msg.substring(0, 40) + '...' : msg;
            RenameConversation(convId, title || '新对话').catch((e: any) => {
                console.error('重命名对话失败', e);
            });
        }

        try {
            const json = buildMessagesJson(msg, imgs);
            let fullContent = '';
            const result = await ChatStream(selectedModel, json, (chunk: string) => {
                if (abortRef.current) return;
                fullContent += chunk;
                setMessages(prev => {
                    const next = [...prev];
                    next[next.length - 1] = { role: 'typing', content: fullContent };
                    return next;
                });
            });
            const finalContent = result || fullContent;

            // 构造最终消息并同时保存
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: finalContent });
                // 持久化
                if (convId) {
                    const title = deriveTitle(next);
                    const msgs = messagesToConvMessages(next);
                    SaveConversation(convId, title, JSON.stringify(msgs)).then(() => {
                        loadConversations();
                    }).catch((e: any) => {
                        console.error('保存对话失败', e);
                        setConvError('保存对话失败: ' + (e.message || e));
                    });
                }
                return next;
            });
        } catch (e: any) {
            const errMsg = '错误: ' + (e.message || e);
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: errMsg });
                return next;
            });
        } finally {
            setSending(false);
        }
    }

    function handleKeyDown(e: React.KeyboardEvent) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    }

    const sidebarConvList = (conversations || []).map(c => {
        const active = c.id === currentConvId;
        const isRenaming = renamingId === c.id;
        return (
            <div
                key={c.id}
                className={`conv-item ${active ? 'active' : ''} ${c.pinned ? 'pinned' : ''}`}
                onClick={() => switchConversation(c.id)}
            >
                {isRenaming ? (
                    <input
                        className="conv-rename-input"
                        value={renameValue}
                        onChange={e => setRenameValue(e.target.value)}
                        onBlur={() => submitRename(c.id)}
                        onKeyDown={e => { if (e.key === 'Enter') submitRename(c.id); if (e.key === 'Escape') setRenamingId(null); }}
                        autoFocus
                        onClick={e => e.stopPropagation()}
                    />
                ) : (
                    <span className="conv-title" title={c.title}>{c.title}</span>
                )}
                <div className="conv-actions">
                    <button
                        className={`conv-btn ${c.pinned ? 'pinned' : ''}`}
                        onClick={e => togglePin(c.id, e)}
                        title={c.pinned ? '取消置顶' : '置顶'}
                    >📌</button>
                    <button className="conv-btn" onClick={e => startRename(c.id, c.title, e)} title="重命名">✏️</button>
                    <button className="conv-btn conv-btn-del" onClick={e => deleteConv(c.id, e)} title="删除">🗑️</button>
                </div>
            </div>
        );
    });

    return (
        <div className="page chat-page">
            <input ref={fileRef} type="file" accept="image/*" multiple hidden onChange={handleFileChange} />

            {/* 对话侧边栏 */}
            <div className="conv-sidebar">
                <div className="conv-sidebar-header">
                    <button className="btn btn-primary btn-sm conv-new-btn" onClick={newConversation}>
                        + 新对话
                    </button>
                </div>
                {convError && <div className="conv-empty conv-error">{convError}</div>}
                <div className="conv-list">
                    {sidebarConvList.length === 0 ? (
                        <div className="conv-empty">暂无对话，点击上方创建</div>
                    ) : sidebarConvList}
                </div>
            </div>

            {/* 主聊天区域 */}
            <div className="chat-main">
                <div className="chat-header">
                    <h1 className="page-title">
                        {currentConvId
                            ? (conversations.find(c => c.id === currentConvId)?.title || '聊天')
                            : '聊天'}
                    </h1>
                    <div className="chat-toolbar">
                        <button className="btn btn-ghost btn-sm" onClick={clearConversation} disabled={sending || messages.length <= 1} title="清空当前会话">
                            清空会话
                        </button>
                    </div>
                </div>

                <div className="chat-messages" ref={chatRef}>
                    {messages.map((msg, i) => (
                        <div key={i} className={`chat-msg ${msg.role}`}>
                            <div className="msg-avatar">
                                {msg.role === 'user' ? 'U' : msg.role === 'assistant' ? 'A' : ''}
                            </div>
                            <div className="msg-wrap">
                                <div className="msg-bubble">
                                    {msg.role === 'typing' && !msg.content ? (
                                        <span className="typing-dots"><span>.</span><span>.</span><span>.</span></span>
                                    ) : renderContent(msg.content, msg.images)}
                                </div>
                                {msg.role === 'assistant' && msg.content && (
                                    <div className="msg-actions">
                                        <button
                                            className={`msg-action-btn ${copiedIdx === i ? 'done' : ''}`}
                                            onClick={() => copyMsg(msg.content, i)}
                                        >
                                            {copiedIdx === i ? '✓ 已复制' : '复制'}
                                        </button>
                                    </div>
                                )}
                            </div>
                        </div>
                    ))}
                </div>

                {attachments.length > 0 && (
                    <div className="chat-attachments">
                        {attachments.map(img => (
                            <div key={img.id} className="attach-thumb">
                                <img src={img.dataUrl} alt={img.name} />
                                <button className="attach-remove" onClick={() => removeImage(img.id)}>×</button>
                            </div>
                        ))}
                    </div>
                )}

                <div className="chat-input">
                    <button className="btn btn-ghost btn-attach" onClick={() => fileRef.current?.click()} title="添加图片">
                        📎
                    </button>
                    <input
                        ref={inputRef}
                        value={input}
                        onChange={e => setInput(e.target.value)}
                        onKeyDown={handleKeyDown}
                        placeholder="输入消息... (Ctrl+V 粘贴图片)"
                        disabled={sending}
                    />
                    <button className="btn btn-primary" onClick={sendMessage} disabled={sending || (!input.trim() && attachments.length === 0)}>
                        {sending ? '发送中...' : '发送'}
                    </button>
                </div>

                {/* 模型选择器 — 从下方弹出向上展开 */}
                <div className="chat-model-bar">
                    <div className="model-dropup" ref={modelDropdownRef}>
                        <button
                            className="model-dropup-trigger"
                            onClick={() => setModelDropdownOpen(v => !v)}
                            disabled={sending}
                        >
                            <span className="model-dropup-name">{selectedModel || '选择模型'}</span>
                            {selectedDesc && <span className="model-dropup-desc">{selectedDesc}</span>}
                            <svg className="model-dropup-chevron" width="12" height="12" viewBox="0 0 24 24"
                                fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round"
                                style={{ transform: modelDropdownOpen ? 'rotate(180deg)' : 'rotate(0deg)' }}>
                                <polyline points="6 9 12 15 18 9" />
                            </svg>
                        </button>
                        {modelDropdownOpen && (
                            <div className="model-dropup-list">
                                {modelsLoading ? (
                                    <div className="model-dropup-empty">加载中...</div>
                                ) : modelsError ? (
                                    <div className="model-dropup-empty model-dropup-error">
                                        加载失败: {modelsError}
                                    </div>
                                ) : models.length === 0 ? (
                                    <div className="model-dropup-empty">暂无可用模型，登录后自动获取</div>
                                ) : (
                                    models.map(m => (
                                        <button
                                            key={m.id}
                                            className={`model-dropup-item ${m.id === selectedModel ? 'active' : ''}`}
                                            onClick={() => { setSelectedModel(m.id); setModelDropdownOpen(false); }}
                                        >
                                            <span className="model-dropup-item-name">{m.id}</span>
                                            {m.description && (
                                                <span className="model-dropup-item-desc">{m.description}</span>
                                            )}
                                        </button>
                                    ))
                                )}
                            </div>
                        )}
                    </div>
                    <span className="chat-stat">{exchangeCount > 0 ? `${exchangeCount} 轮对话` : ''}</span>
                </div>
            </div>
        </div>
    );
}
