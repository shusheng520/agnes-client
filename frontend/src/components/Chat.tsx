import { useState, useEffect, useRef } from 'react';
import { ListModels, ChatStream } from '../../wailsjs/go/main/App';
import { main } from '../../wailsjs/go/models';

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

export default function ChatPage() {
    const [models, setModels] = useState<main.ModelInfo[]>([]);
    const [selectedModel, setSelectedModel] = useState('');
    const [messages, setMessages] = useState<Message[]>([
        { role: 'system', content: '你好！我是 Agnes Client，有什么可以帮你的？' }
    ]);
    const [input, setInput] = useState('');
    const [sending, setSending] = useState(false);
    const [attachments, setAttachments] = useState<ImageAttachment[]>([]);
    const chatRef = useRef<HTMLDivElement>(null);
    const inputRef = useRef<HTMLInputElement>(null);
    const fileRef = useRef<HTMLInputElement>(null);
    const abortRef = useRef(false);

    useEffect(() => {
        ListModels().then(ms => {
            setModels(ms);
            if (ms.length > 0) setSelectedModel(ms[0].id);
        }).catch(() => {});
    }, []);

    useEffect(() => {
        if (chatRef.current) {
            chatRef.current.scrollTop = chatRef.current.scrollHeight;
        }
    }, [messages]);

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

    async function sendMessage() {
        if ((!input.trim() && attachments.length === 0) || sending) return;
        const msg = input.trim();
        const imgs = attachments;
        setInput('');
        setAttachments([]);
        setSending(true);
        abortRef.current = false;

        const userMsg: Message = { role: 'user', content: msg };
        if (imgs.length > 0) userMsg.images = imgs.map(a => a.dataUrl);
        setMessages(prev => [...prev, userMsg, { role: 'typing', content: '' }]);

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
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: result || fullContent });
                return next;
            });
        } catch (e: any) {
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: '错误: ' + (e.message || e) });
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

    return (
        <div className="page chat-page">
            <input ref={fileRef} type="file" accept="image/*" multiple hidden onChange={handleFileChange} />

            <div className="chat-header">
                <h1 className="page-title">聊天</h1>
                <select className="model-select" value={selectedModel} onChange={e => setSelectedModel(e.target.value)}>
                    {models.map(m => (
                        <option key={m.id} value={m.id}>{m.id}</option>
                    ))}
                </select>
            </div>

            <div className="chat-messages" ref={chatRef}>
                {messages.map((msg, i) => (
                    <div key={i} className={`chat-msg ${msg.role}`}>
                        <div className="msg-avatar">
                            {msg.role === 'user' ? 'U' : msg.role === 'assistant' ? 'A' : ''}
                        </div>
                        <div className="msg-bubble">
                            {msg.role === 'typing' && !msg.content ? (
                                <span className="typing-dots"><span>.</span><span>.</span><span>.</span></span>
                            ) : renderContent(msg.content, msg.images)}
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
        </div>
    );
}
