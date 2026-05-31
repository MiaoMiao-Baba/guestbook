let messages = [];
let cursor = null;
let loading = false;
let hasMore = true;
let pendingFiles = [];
let currentRoom = '1001';
let isNewUser = false;
let maxRooms = 20;

const DEFAULT_AVATARS = ['🐱','🐶','🐰','🐼','🐨','🐯','🦊','🐸','🐵','🦁','🐮','🐷','🐭','🐹','🦄','🐙'];
const DEFAULT_NAMES = ['苹果','香蕉','橘子','西瓜','草莓','葡萄','芒果','樱桃','桃子','柠檬','蓝天','白云','星星','月亮','太阳','闪电'];

let user = { name: '', avatar: '' };

const messageList = document.getElementById('message-list');
const loadMoreEl = document.getElementById('load-more');
const textInput = document.getElementById('text-input');
const sendBtn = document.getElementById('send-btn');
const addFileBtn = document.getElementById('add-file-btn');
const fileInput = document.getElementById('file-input');
const previewArea = document.getElementById('preview-area');
const msgsContainer = document.getElementById('messages');

document.addEventListener('DOMContentLoaded', () => {
    initUser();
    fetchLimits();

    loadMessages();

    msgsContainer.addEventListener('scroll', () => {
        const dist = msgsContainer.scrollHeight - msgsContainer.scrollTop - msgsContainer.clientHeight;
        if (dist < 80 && !loading && hasMore) {
            loadMessages();
        }
    });

    sendBtn.addEventListener('click', sendMessage);

    addFileBtn.addEventListener('click', () => fileInput.click());
    fileInput.addEventListener('change', () => {
        for (const file of fileInput.files) {
            addPendingFile(file);
        }
        fileInput.value = '';
    });

    textInput.addEventListener('input', () => {
        textInput.style.height = 'auto';
        textInput.style.height = textInput.scrollHeight + 'px';
    });

    document.addEventListener('paste', handlePaste);
    document.addEventListener('dragover', (e) => { e.preventDefault(); });
    document.addEventListener('drop', handleDrop);

    let drag = false, dragY = 0, dragScroll = 0;
    msgsContainer.addEventListener('mousedown', (e) => {
        if (e.target.closest('button, a, .message-expire, .image-overlay')) return;
        drag = true; dragY = e.clientY; dragScroll = msgsContainer.scrollTop;
        msgsContainer.style.cursor = 'grabbing'; msgsContainer.style.userSelect = 'none';
    });
    document.addEventListener('mousemove', (e) => {
        if (!drag) return;
        msgsContainer.scrollTop = dragScroll + (dragY - e.clientY);
    });
    document.addEventListener('mouseup', () => {
        if (drag) { drag = false; msgsContainer.style.cursor = ''; msgsContainer.style.userSelect = ''; }
    });

    setInterval(updateCountdowns, 1000);
    setInterval(pollNewMessages, 5000);

    document.getElementById('user-info-btn').addEventListener('click', () => { isNewUser = false; showUserModal(); });
    document.getElementById('room-switch-btn').addEventListener('click', (e) => { e.stopPropagation(); toggleRoomPanel(); });
    document.getElementById('room-edit-btn').addEventListener('click', startEditRoom);
    document.getElementById('room-edit-input').addEventListener('keydown', (e) => { if (e.key === 'Enter') saveEditRoom(); });
    document.getElementById('room-edit-input').addEventListener('blur', saveEditRoom);
    document.getElementById('room-enter-btn').addEventListener('click', enterRoom);
    document.getElementById('room-input').addEventListener('keydown', (e) => { if (e.key === 'Enter') enterRoom(); });
    document.getElementById('room-select-enter-btn').addEventListener('click', enterRoomSelect);
    document.getElementById('room-select-input').addEventListener('keydown', (e) => { if (e.key === 'Enter') enterRoomSelect(); });
    document.addEventListener('click', (e) => { if (!e.target.closest('.room-panel, .header-action-btn') && e.target.id !== 'room-switch-btn') closeRoomPanel(); });
});

async function loadMessages() {
    if (loading || !hasMore) return;
    loading = true;
    loadMoreEl.style.display = 'block';

    let url = '/api/items?room=' + encodeURIComponent(currentRoom) + '&limit=20';
    if (cursor !== null) url += '&before=' + cursor;

    try {
        const res = await fetch(url);
        const data = await res.json();

        if (data.items.length === 0) {
            hasMore = false;
            loadMoreEl.style.display = 'none';
            loading = false;
            return;
        }

        if (data.items.length < 20) {
            hasMore = false;
        }

        if (messages.length === 0) {
            messages = data.items;
        } else {
            messages = [...messages, ...data.items];
        }
        cursor = data.items[data.items.length - 1].id;

        render();

    } catch (err) {
        console.error('加载失败:', err);
    }

    loading = false;
    if (!hasMore) loadMoreEl.style.display = 'none';
}

async function sendMessage() {
    const text = textInput.value.trim();
    if (!text && pendingFiles.length === 0) return;

    const formData = new FormData();
    if (text) formData.append('content', text);
    formData.append('room_id', currentRoom);
    formData.append('user_name', user.name);
    formData.append('user_avatar', user.avatar);
    for (const file of pendingFiles) {
        formData.append('files', file);
    }

    sendBtn.disabled = true;

    try {
        const res = await fetch('/api/items', { method: 'POST', body: formData });
        if (!res.ok) {
            const text = await res.text();
            showToast(text || '发送失败');
            sendBtn.disabled = false;
            return;
        }
        const data = await res.json();

        messages.unshift(data.item);

        textInput.value = '';
        textInput.style.height = 'auto';
        pendingFiles = [];
        previewArea.innerHTML = '';

        render();

    } catch (err) {
        console.error('发送失败:', err);
    }

    sendBtn.disabled = false;
}

function handlePaste(e) {
    const items = (e.clipboardData || e.originalEvent.clipboardData).items;
    for (const item of items) {
        if (item.type.startsWith('image/')) {
            e.preventDefault();
            const file = item.getAsFile();
            if (file) addPendingFile(file);
        }
    }
}

function handleDrop(e) {
    e.preventDefault();
    const files = e.dataTransfer.files;
    for (const file of files) {
        addPendingFile(file);
    }
}

function addPendingFile(file) {
    pendingFiles.push(file);
    updatePreview();
}

function removePendingFile(index) {
    pendingFiles.splice(index, 1);
    updatePreview();
}

function updatePreview() {
    previewArea.innerHTML = '';
    for (let i = 0; i < pendingFiles.length; i++) {
        const file = pendingFiles[i];
        const div = document.createElement('div');
        div.className = 'preview-item';

        if (file.type.startsWith('image/')) {
            const img = document.createElement('img');
            img.src = URL.createObjectURL(file);
            div.appendChild(img);
        }

        const info = document.createElement('span');
        info.className = 'preview-info';
        info.textContent = file.name + ' (' + formatSize(file.size) + ')';
        div.appendChild(info);

        const remove = document.createElement('button');
        remove.innerHTML = '&#10005;';
        remove.onclick = () => removePendingFile(i);
        div.appendChild(remove);

        previewArea.appendChild(div);
    }
}

function render() {
    messageList.innerHTML = '';

    for (const item of messages) {
        const card = document.createElement('div');
        card.className = 'message-card';
        card.setAttribute('data-id', item.id);
        if (item.user_name) {
            const c = userColor(item.user_name);
            card.style.borderLeftColor = c.border;
            card.style.background = c.bg;
        }

        const header = document.createElement('div');
        header.className = 'message-header';

        const userDiv = document.createElement('div');
        userDiv.className = 'message-user';

        const avatar = document.createElement('span');
        avatar.className = 'message-avatar';
        avatar.textContent = item.user_avatar || '👤';

        const nameEl = document.createElement('span');
        nameEl.className = 'message-name';
        nameEl.textContent = item.user_name || '未知';

        userDiv.appendChild(avatar);
        userDiv.appendChild(nameEl);

        const metaDiv = document.createElement('div');
        metaDiv.className = 'message-meta';

        const timeAgo = document.createElement('span');
        timeAgo.className = 'message-time';
        timeAgo.textContent = item.time_ago;

        const actionBtn = document.createElement('button');
        actionBtn.className = 'copy-btn';
        if (item.attachments && item.attachments.length > 0) {
            actionBtn.textContent = '下载';
            actionBtn.onclick = (e) => { e.stopPropagation(); downloadAttachment(item.attachments[0]); };
        } else {
            actionBtn.textContent = '复制';
            actionBtn.onclick = (e) => { e.stopPropagation(); copyText(item.content, actionBtn); };
        }

        const expireBtn = document.createElement('span');
        expireBtn.className = 'message-expire';
        expireBtn.setAttribute('data-id', item.id);
        expireBtn.textContent = '过期时间: ' + item.expires_in;
        expireBtn.onclick = (e) => showExpireMenu(e, item.id);

        metaDiv.appendChild(timeAgo);
        metaDiv.appendChild(actionBtn);
        metaDiv.appendChild(expireBtn);

        header.appendChild(userDiv);
        header.appendChild(metaDiv);
        card.appendChild(header);

        if (item.content) {
            const content = document.createElement('div');
            content.className = 'message-content';
            content.textContent = item.content;
            card.appendChild(content);

            requestAnimationFrame(() => {
                if (content.scrollHeight > content.clientHeight + 2) {
                    const toggleBtn = document.createElement('button');
                    toggleBtn.className = 'copy-btn';
                    toggleBtn.textContent = '展开全部';
                    toggleBtn.style.marginTop = '6px';
                    toggleBtn.onclick = (e) => {
                        e.stopPropagation();
                        const expanded = content.classList.toggle('expanded');
                        toggleBtn.textContent = expanded ? '收起' : '展开全部';
                    };
                    card.appendChild(toggleBtn);
                }
            });
        }

        if (item.attachments && item.attachments.length > 0) {
            const attsDiv = document.createElement('div');
            attsDiv.className = 'message-attachments';

            for (const att of item.attachments) {
                const attEl = document.createElement('div');
                attEl.className = 'attachment-item';

                if (att.mime_type && att.mime_type.startsWith('image/')) {
                    attEl.className = 'attachment-item attachment-img';
                    const img = document.createElement('img');
                    img.src = '/file/' + att.file_path;
                    img.className = 'attachment-image';
                    img.loading = 'lazy';
                    img.setAttribute('data-img', att.file_path);
                    img.onclick = () => showImageOverlay(att.file_path);
                    attEl.appendChild(img);
                } else {
                    const icon = document.createElement('span');
                    icon.className = 'attachment-icon';
                    icon.textContent = '📄';

                    const name = document.createElement('span');
                    name.className = 'attachment-name';
                    name.textContent = att.file_name;

                    const size = document.createElement('span');
                    size.className = 'attachment-size';
                    size.textContent = formatSize(att.file_size);

                    const dl = document.createElement('a');
                    dl.className = 'attachment-download';
                    dl.href = '/file/' + att.file_path;
                    dl.textContent = '下载';
                    dl.setAttribute('download', att.file_name);

                    attEl.appendChild(icon);
                    attEl.appendChild(name);
                    attEl.appendChild(size);
                    attEl.appendChild(dl);
                }

                attsDiv.appendChild(attEl);
            }

            card.appendChild(attsDiv);
        }

        messageList.appendChild(card);
    }
}

function updateCountdowns() {
    for (const el of document.querySelectorAll('.message-expire')) {
        const id = parseInt(el.getAttribute('data-id'));
        const item = messages.find(m => m.id === id);
        if (!item || !item.expires_at) continue;

        const expiresAt = new Date(item.expires_at);
        const remaining = expiresAt - new Date();

        if (remaining <= 0) {
            el.textContent = '已过期';
            el.classList.add('expired');
        } else {
            el.classList.remove('expired');
            el.textContent = '过期时间: ' + formatCountdown(remaining);
        }
    }
}

function showExpireMenu(e, itemId) {
    e.stopPropagation();

    const existing = document.querySelector('.expire-menu');
    if (existing) existing.remove();

    const menu = document.createElement('div');
    menu.className = 'expire-menu';

    const options = [
        { label: '1 小时', value: '1h' },
        { label: '6 小时', value: '6h' },
        { label: '24 小时', value: '24h' },
        { label: '7 天', value: '7d' },
        { label: '30 天', value: '30d' },
        { label: '永久保留', value: 'never' },
        { label: '立即删除', value: 'delete', danger: true },
    ];

    for (const opt of options) {
        const btn = document.createElement('button');
        btn.textContent = opt.label;
        if (opt.danger) btn.style.color = 'var(--danger)';
        btn.onclick = async () => {
            menu.remove();
            if (opt.value === 'delete') {
                await deleteItem(itemId);
            } else {
                await updateExpiration(itemId, opt.value);
            }
        };
        menu.appendChild(btn);
    }

    document.body.appendChild(menu);

    const rect = e.target.getBoundingClientRect();
    menu.style.top = Math.min(rect.bottom + 4, window.innerHeight - 220) + 'px';
    menu.style.left = Math.min(rect.left, window.innerWidth - 140) + 'px';

    setTimeout(() => {
        const handler = () => { menu.remove(); document.removeEventListener('click', handler); };
        document.addEventListener('click', handler);
    }, 10);
}

async function updateExpiration(itemId, time) {
    try {
        const res = await fetch('/api/items/' + itemId + '/expire', {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ time }),
        });
        const data = await res.json();

        const idx = messages.findIndex(m => m.id === itemId);
        if (idx >= 0) {
            messages[idx].expires_at = data.expires_at;
            messages[idx].expires_in = data.expires_in;
        }

        render();
    } catch (err) {
        console.error('修改过期时间失败:', err);
    }
}

function showImageOverlay(currentPath) {
    const allImages = [];
    for (const item of messages) {
        if (item.attachments) {
            for (const att of item.attachments) {
                if (att.mime_type && att.mime_type.startsWith('image/')) {
                    allImages.push(att.file_path);
                }
            }
        }
    }

    let idx = allImages.indexOf(currentPath);

    const overlay = document.createElement('div');
    overlay.className = 'image-overlay';

    const img = document.createElement('img');
    img.src = '/file/' + currentPath;

    const prevBtn = document.createElement('button');
    prevBtn.className = 'overlay-nav overlay-prev';
    prevBtn.innerHTML = '&#10094;';

    const nextBtn = document.createElement('button');
    nextBtn.className = 'overlay-nav overlay-next';
    nextBtn.innerHTML = '&#10095;';

    function navigateTo(i) {
        idx = i;
        img.src = '/file/' + allImages[idx];
        prevBtn.style.display = idx > 0 ? '' : 'none';
        nextBtn.style.display = idx < allImages.length - 1 ? '' : 'none';
    }

    prevBtn.onclick = (e) => { e.stopPropagation(); if (idx > 0) navigateTo(idx - 1); };
    nextBtn.onclick = (e) => { e.stopPropagation(); if (idx < allImages.length - 1) navigateTo(idx + 1); };

    if (allImages.length > 1 && idx > 0) prevBtn.style.display = ''; else prevBtn.style.display = 'none';
    overlay.appendChild(prevBtn);
    overlay.appendChild(img);
    if (allImages.length > 1 && idx < allImages.length - 1) nextBtn.style.display = ''; else nextBtn.style.display = 'none';
    overlay.appendChild(nextBtn);

    overlay.onclick = (e) => {
        if (e.target === overlay) { overlay.remove(); }
    };

    function keyHandler(e) {
        if (e.key === 'Escape') { overlay.remove(); document.removeEventListener('keydown', keyHandler); }
        if (e.key === 'ArrowLeft' && idx > 0) navigateTo(idx - 1);
        if (e.key === 'ArrowRight' && idx < allImages.length - 1) navigateTo(idx + 1);
    }
    document.addEventListener('keydown', keyHandler);

    new MutationObserver(() => {
        if (!overlay.isConnected) document.removeEventListener('keydown', keyHandler);
    }).observe(overlay, { childList: true });

    document.body.appendChild(overlay);
}

function downloadAttachment(att) {
    const a = document.createElement('a');
    a.href = '/file/' + att.file_path;
    a.download = att.file_name;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
}

async function copyText(text, btn) {
    try {
        await navigator.clipboard.writeText(text);
        btn.textContent = '已复制';
        btn.classList.add('copied');
        setTimeout(() => { btn.textContent = '复制'; btn.classList.remove('copied'); }, 1500);
    } catch (err) {
        console.error('复制失败:', err);
    }
}

async function pollNewMessages() {
    if (messages.length === 0) return;
    const newestId = messages[0].id;
    try {
        const res = await fetch('/api/items?room=' + encodeURIComponent(currentRoom) + '&after=' + newestId);
        const data = await res.json();
        if (data.items.length > 0) {
            data.items.reverse();
            for (const item of data.items) {
                messages.unshift(item);
            }
            render();
        }
    } catch (err) {
        // ignore polling errors
    }
}

async function deleteItem(itemId) {
    if (!confirm('确定删除这条消息？')) return;
    try {
        await fetch('/api/items/' + itemId, { method: 'DELETE' });
        messages = messages.filter(m => m.id !== itemId);
        render();
    } catch (err) {
        console.error('删除失败:', err);
    }
}

function initUser() {
    const savedRoom = localStorage.getItem('guestbook_room');
    if (savedRoom) currentRoom = savedRoom;

    const saved = localStorage.getItem('guestbook_user');
    if (saved) {
        try { user = JSON.parse(saved); } catch(e) {}
        if (user.name && user.avatar) {
            updateHeaderUser();
            updateRoomButton();
            verifyRoom();
            return;
        }
    }
    user.avatar = DEFAULT_AVATARS[Math.floor(Math.random() * DEFAULT_AVATARS.length)];
    user.name = DEFAULT_NAMES[Math.floor(Math.random() * DEFAULT_NAMES.length)];
    isNewUser = true;
    showUserModal();
}

async function verifyRoom() {
    try {
        const res = await fetch('/api/rooms');
        const data = await res.json();
        if (!data.rooms || !data.rooms.includes(currentRoom)) {
            showRoomSelectModal();
        }
    } catch(e) {
        // proceed without room check
    }
}

function showUserModal() {
    const modal = document.getElementById('user-modal');
    const picker = document.getElementById('avatar-picker');
    const nameInput = document.getElementById('name-input');
    const saveBtn = document.getElementById('save-user-btn');

    nameInput.value = user.name;
    saveBtn.textContent = isNewUser ? '下一步' : '保存';

    picker.innerHTML = '';
    for (const av of DEFAULT_AVATARS) {
        const opt = document.createElement('button');
        opt.className = 'avatar-option';
        if (av === user.avatar) opt.classList.add('selected');
        opt.textContent = av;
        opt.onclick = () => {
            picker.querySelectorAll('.avatar-option').forEach(o => o.classList.remove('selected'));
            opt.classList.add('selected');
            user.avatar = av;
        };
        picker.appendChild(opt);
    }

    modal.style.display = 'flex';
}

document.getElementById('save-user-btn').addEventListener('click', () => {
    const nameInput = document.getElementById('name-input');
    const name = nameInput.value.trim();
    if (name) user.name = name;
    if (!user.name) user.name = DEFAULT_NAMES[Math.floor(Math.random() * DEFAULT_NAMES.length)];

    localStorage.setItem('guestbook_user', JSON.stringify(user));
    document.getElementById('user-modal').style.display = 'none';
    updateHeaderUser();
    if (isNewUser) { isNewUser = false; showRoomSelectModal(); }
});

function userColor(name) {
    let hash = 0;
    for (let i = 0; i < name.length; i++) {
        hash = name.charCodeAt(i) + ((hash << 5) - hash);
    }
    const hue = Math.abs(hash % 360);
    return {
        bg: `hsla(${hue}, 35%, 14%, 0.9)`,
        border: `hsl(${hue}, 55%, 40%)`
    };
}

function updateRoomButton() {
    document.getElementById('room-display').textContent = '#' + currentRoom;
}

function updateHeaderUser() {
    document.getElementById('header-avatar').textContent = user.avatar || '👤';
    document.getElementById('header-name').textContent = user.name || '...';
}

function startEditRoom() {
    const display = document.getElementById('room-display');
    const input = document.getElementById('room-edit-input');
    input.value = currentRoom;
    input.style.display = '';
    display.style.display = 'none';
    input.focus();
}

async function saveEditRoom() {
    const input = document.getElementById('room-edit-input');
    const display = document.getElementById('room-display');
    if (input.style.display === 'none') return;
    const newID = input.value.trim();
    input.style.display = 'none';
    display.style.display = '';
    if (!newID || newID === currentRoom) return;

    try {
        const res = await fetch('/api/rooms', {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ old_id: currentRoom, new_id: newID })
        });
        if (!res.ok) { const t = await res.text(); showToast(t); return; }
        currentRoom = newID;
        localStorage.setItem('guestbook_room', currentRoom);
        updateRoomButton();
        resetAndLoad();
    } catch (err) {
        console.error('重命名失败:', err);
    }
}

async function toggleRoomPanel() {
    const panel = document.getElementById('room-panel');
    if (panel.style.display === 'none') {
        const rooms = await fetchRooms();
        renderRoomList(rooms);
        panel.style.display = 'block';
    } else {
        panel.style.display = 'none';
    }
}

function closeRoomPanel() {
    document.getElementById('room-panel').style.display = 'none';
}

async function fetchRooms() {
    try {
        const res = await fetch('/api/rooms');
        const data = await res.json();
        return data.rooms || [];
    } catch (e) { return []; }
}

async function fetchLimits() {
    try {
        const res = await fetch('/api/limits');
        const data = await res.json();
        if (data.max_rooms) maxRooms = data.max_rooms;
    } catch (e) {}
}

function renderRoomList(rooms) {
    const list = document.getElementById('room-list');
    list.innerHTML = '';
    for (const r of rooms) {
        if (r === currentRoom) continue;
        const btn = document.createElement('button');
        btn.className = 'room-item';
        btn.textContent = '#' + r;
        btn.onclick = () => { closeRoomPanel(); switchRoom(r); };
        list.appendChild(btn);
    }
}

async function showRoomSelectModal() {
    const modal = document.getElementById('room-select-modal');
    const list = document.getElementById('room-select-list');
    const input = document.getElementById('room-select-input');
    input.value = currentRoom || '1001';

    const rooms = await fetchRooms();
    list.innerHTML = '';
    for (const r of rooms) {
        const btn = document.createElement('button');
        btn.className = 'room-item';
        btn.textContent = '#' + r;
        btn.onclick = () => { selectRoom(r); };
        list.appendChild(btn);
    }
    modal.style.display = 'flex';
    input.focus();
}

function enterRoomSelect() {
    const input = document.getElementById('room-select-input');
    const room = input.value.trim();
    if (room) selectRoom(room);
}

function selectRoom(room) {
    document.getElementById('room-select-modal').style.display = 'none';
    if (room === currentRoom) return;
    doSwitchRoom(room);
}

async function switchRoom(room) {
    if (room === currentRoom) return;
    const rooms = await fetchRooms();
    if (!rooms.includes(room) && rooms.length >= maxRooms) {
        showToast('房间数已达上限 ' + maxRooms + ' 个');
        return;
    }
    doSwitchRoom(room);
}

async function enterRoom() {
    const input = document.getElementById('room-input');
    const room = input.value.trim();
    input.value = '';
    if (!room) return;
    closeRoomPanel();
    if (room === currentRoom) return;
    const rooms = await fetchRooms();
    if (!rooms.includes(room) && rooms.length >= maxRooms) {
        showToast('房间数已达上限 ' + maxRooms + ' 个');
        return;
    }
    doSwitchRoom(room);
}

function doSwitchRoom(room) {
    currentRoom = room;
    localStorage.setItem('guestbook_room', currentRoom);
    updateRoomButton();
    resetAndLoad();
}

function resetAndLoad() {
    messages = [];
    cursor = null;
    hasMore = true;
    messageList.innerHTML = '';
    loadMessages();
}

function formatSize(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1048576) return (bytes / 1024).toFixed(1) + ' KB';
    if (bytes < 1073741824) return (bytes / 1048576).toFixed(1) + ' MB';
    return (bytes / 1073741824).toFixed(1) + ' GB';
}

function formatCountdown(ms) {
    if (ms < 60000) return Math.floor(ms / 1000) + 's';
    if (ms < 3600000) return Math.floor(ms / 60000) + 'm';
    if (ms < 86400000) {
        const h = Math.floor(ms / 3600000);
        const m = Math.floor((ms % 3600000) / 60000);
        return h + 'h' + (m > 0 ? m + 'm' : '');
    }
    const d = Math.floor(ms / 86400000);
    const h = Math.floor((ms % 86400000) / 3600000);
    return d + 'd' + (h > 0 ? h + 'h' : '');
}

function showToast(msg) {
    const el = document.getElementById('toast');
    el.textContent = msg;
    el.style.display = 'block';
    setTimeout(() => { el.style.display = 'none'; }, 3000);
}
