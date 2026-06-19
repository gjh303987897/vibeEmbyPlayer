import {useEffect, useMemo, useRef, useState} from 'react';
import {
    Alert,
    App as AntApp,
    Avatar,
    Button,
    Card,
    Checkbox,
    ConfigProvider,
    Empty,
    Form,
    Image,
    Input,
    Layout,
    List,
    Modal,
    Pagination,
    Select,
    Space,
    Spin,
    Statistic,
    Switch,
    Table,
    Tabs,
    Tag,
    Typography,
    theme,
} from 'antd';
import {
    ArrowLeft,
    ArrowRight,
    BarChart3,
    Database,
    Film,
    FolderOpen,
    Gauge,
    HardDrive,
    Library,
    LogIn,
    MonitorPlay,
    Play,
    Plus,
    Search,
    Settings,
    Trash2,
    UserRound,
} from 'lucide-react';
import './App.css';
import {
    DeleteAccount,
    FindMPVInPATH,
    GetContinueWatching,
    GetItemDetail,
    GetLibraryItems,
    GetMPVStatus,
    GetStatsSummary,
    ListAccounts,
    Login,
    SaveMPVPath,
    SelectAccount,
    StartPlayback,
    UpdateAccountProxy,
} from '../wailsjs/go/main/App';
import {account, emby, player, settings, stats} from '../wailsjs/go/models';

type View = 'loading' | 'login' | 'accounts' | 'library' | 'category' | 'detail' | 'settings' | 'stats';
type LoginFormValues = {
    type: string;
    endpoint: string;
    username: string;
    password: string;
    displayName?: string;
    rememberPassword: boolean;
    autoLogin: boolean;
    proxyEnabled: boolean;
    proxyUrl?: string;
};

const sourceTypes = [
    {label: 'Emby', value: 'Emby'},
    {label: 'WebDav', value: 'WebDav'},
    {label: 'SMB', value: 'SMB'},
];

const sortOptions = [
    {label: '名称', value: 'SortName'},
    {label: '添加时间', value: 'DateCreated'},
    {label: '年份', value: 'ProductionYear'},
];

const filterOptions = [
    {label: '全部', value: ''},
    {label: '未播放', value: 'IsUnplayed'},
    {label: '已播放', value: 'IsPlayed'},
    {label: '可继续观看', value: 'IsResumable'},
];

function Shell() {
    const {message} = AntApp.useApp();
    const [view, setView] = useState<View>('loading');
    const [accounts, setAccounts] = useState<account.PublicAccount[]>([]);
    const [activeAccount, setActiveAccount] = useState<account.PublicAccount | null>(null);
    const [libraries, setLibraries] = useState<emby.Library[]>([]);
    const [continueItems, setContinueItems] = useState<emby.ItemSummary[]>([]);
    const [libraryError, setLibraryError] = useState('');
    const [accountQuery, setAccountQuery] = useState('');
    const [loadingAccounts, setLoadingAccounts] = useState(false);
    const [selectingAccountID, setSelectingAccountID] = useState('');
    const [selectedLibrary, setSelectedLibrary] = useState<emby.Library | null>(null);
    const [categoryItems, setCategoryItems] = useState<emby.ItemSummary[]>([]);
    const [categoryTotal, setCategoryTotal] = useState(0);
    const [categoryPage, setCategoryPage] = useState(1);
    const [categorySort, setCategorySort] = useState('SortName');
    const [categoryOrder, setCategoryOrder] = useState('Ascending');
    const [categoryFilter, setCategoryFilter] = useState('');
    const [categorySearch, setCategorySearch] = useState('');
    const [categoryLoading, setCategoryLoading] = useState(false);
    const [detail, setDetail] = useState<emby.ItemDetail | null>(null);
    const [detailLoading, setDetailLoading] = useState(false);
    const [selectedMediaSource, setSelectedMediaSource] = useState('');
    const [mpvStatus, setMPVStatus] = useState<settings.MPVStatus | null>(null);
    const [statsSummary, setStatsSummary] = useState<stats.Summary | null>(null);
    const [proxyEditingAccount, setProxyEditingAccount] = useState<account.PublicAccount | null>(null);
    const [savingAccountProxy, setSavingAccountProxy] = useState(false);
    const [loginForm] = Form.useForm<LoginFormValues>();
    const [mpvForm] = Form.useForm<{path: string}>();
    const [accountProxyForm] = Form.useForm<{enabled: boolean; url: string}>();
    const accountProxyEnabled = Form.useWatch('enabled', accountProxyForm);

    const filteredAccounts = useMemo(() => {
        const keyword = accountQuery.trim().toLowerCase();
        if (!keyword) return accounts;
        return accounts.filter((item) => [
            item.displayName,
            item.username,
            item.endpoint,
            item.serverName,
            item.type,
        ].filter(Boolean).some((value) => value!.toLowerCase().includes(keyword)));
    }, [accountQuery, accounts]);

    useEffect(() => {
        void refreshAccounts(true);
        void refreshMPVStatus();
    }, []);

    useEffect(() => {
        if (view === 'category' && selectedLibrary && activeAccount) {
            void loadCategory();
        }
    }, [view, selectedLibrary?.id, categoryPage, categorySort, categoryOrder, categoryFilter]);

    async function refreshAccounts(initial = false) {
        setLoadingAccounts(true);
        try {
            const result = await ListAccounts();
            setAccounts(result ?? []);
            if (initial) setView(result && result.length > 0 ? 'accounts' : 'login');
        } catch (error) {
            message.error(errorMessage(error));
            if (initial) setView('login');
        } finally {
            setLoadingAccounts(false);
        }
    }

    async function refreshLibrary(accountItem: account.PublicAccount, libs: emby.Library[]) {
        setActiveAccount(accountItem);
        setLibraries(libs ?? []);
        setView('library');
        try {
            const resume = await GetContinueWatching(accountItem.id);
            setContinueItems(resume ?? []);
        } catch (error) {
            setContinueItems([]);
            message.warning(`继续观看加载失败：${errorMessage(error)}`);
        }
    }

    function enterGuestLibrary() {
        setActiveAccount(null);
        setLibraries([]);
        setContinueItems([]);
        setLibraryError('');
        setView('library');
    }

    function openLogin(prefill?: Partial<LoginFormValues>) {
        loginForm.setFieldsValue({
            type: 'Emby',
            rememberPassword: true,
            autoLogin: false,
            proxyEnabled: false,
            proxyUrl: '',
            ...prefill,
        });
        setView('login');
    }

    async function submitLogin(values: LoginFormValues) {
        if (values.type !== 'Emby') {
            message.info(`${values.type} 暂未支持`);
            return;
        }
        const request = account.LoginRequest.createFrom({
            type: values.type,
            endpoint: values.endpoint,
            username: values.username,
            password: values.password,
            displayName: values.displayName ?? '',
            rememberPassword: values.autoLogin ? true : values.rememberPassword,
            autoLogin: values.autoLogin,
            proxy: {enabled: values.proxyEnabled, url: values.proxyUrl ?? ''},
        });
        try {
            const response = await Login(request);
            setLibraryError(response.libraryError ?? '');
            await refreshAccounts(false);
            await refreshLibrary(response.account, response.libraries ?? []);
            message.success(response.libraryError ? '登录成功，但媒体库拉取失败' : '登录成功');
        } catch (error) {
            message.error(errorMessage(error));
        }
    }

    async function selectAccount(item: account.PublicAccount) {
        setSelectingAccountID(item.id);
        try {
            const response = await SelectAccount(item.id);
            if (response.needsLogin) {
                message.warning(response.message || '请重新登录');
                openLogin({
                    type: item.type,
                    endpoint: item.endpoint,
                    username: item.username,
                    displayName: item.displayName,
                    rememberPassword: item.rememberPassword,
                    autoLogin: item.autoLogin,
                    proxyEnabled: item.proxy?.enabled,
                    proxyUrl: item.proxy?.url,
                });
                return;
            }
            setLibraryError(response.libraryError ?? '');
            await refreshLibrary(response.account, response.libraries ?? []);
        } catch (error) {
            message.error(errorMessage(error));
        } finally {
            setSelectingAccountID('');
        }
    }

    async function deleteAccount(item: account.PublicAccount) {
        Modal.confirm({
            title: '删除账号',
            content: `确认删除 ${item.displayName}？本地保存的凭据会一并移除。`,
            okText: '删除',
            cancelText: '取消',
            okButtonProps: {danger: true},
            async onOk() {
                await DeleteAccount(item.id);
                message.success('账号已删除');
                const nextAccounts = await ListAccounts();
                setAccounts(nextAccounts ?? []);
                if (!nextAccounts || nextAccounts.length === 0) setView('login');
            },
        });
    }

    function openLibrary(library: emby.Library) {
        setSelectedLibrary(library);
        setCategoryPage(1);
        setCategoryItems([]);
        setCategoryTotal(0);
        setView('category');
    }

    async function loadCategory() {
        if (!activeAccount || !selectedLibrary) return;
        setCategoryLoading(true);
        try {
            const response = await GetLibraryItems(activeAccount.id, emby.ItemsQuery.createFrom({
                parentId: selectedLibrary.id,
                startIndex: (categoryPage - 1) * 24,
                limit: 24,
                sortBy: categorySort,
                sortOrder: categoryOrder,
                filter: categoryFilter,
                searchTerm: categorySearch,
            }));
            setCategoryItems(response.items ?? []);
            setCategoryTotal(response.totalRecordCount ?? 0);
        } catch (error) {
            message.error(errorMessage(error));
        } finally {
            setCategoryLoading(false);
        }
    }

    async function openDetail(item: emby.ItemSummary) {
        if (!activeAccount) return;
        setDetailLoading(true);
        setDetail(null);
        setView('detail');
        try {
            const response = await GetItemDetail(activeAccount.id, item.id);
            setDetail(response);
            setSelectedMediaSource(response.mediaSources?.[0]?.id ?? '');
        } catch (error) {
            message.error(errorMessage(error));
        } finally {
            setDetailLoading(false);
        }
    }

    async function startPlayback() {
        if (!activeAccount || !detail) return;
        await startItemPlayback(detail);
    }

    async function startItemPlayback(item: emby.ItemSummary, mediaSourceId = '') {
        if (!activeAccount) return;
        try {
            const response = await StartPlayback(player.StartRequest.createFrom({
                accountId: activeAccount.id,
                itemId: item.id,
                itemName: item.name,
                mediaSourceId,
            }));
            message.success(response.message || '已调用 mpv 播放');
        } catch (error) {
            message.error(errorMessage(error));
        }
    }

    async function refreshMPVStatus() {
        const status = await GetMPVStatus();
        setMPVStatus(status);
        mpvForm.setFieldsValue({path: status.path});
    }

    async function saveMPVPath(values: {path: string}) {
        try {
            const status = await SaveMPVPath(values.path);
            setMPVStatus(status);
            message.success('mpv 路径已保存');
        } catch (error) {
            message.error(errorMessage(error));
            void refreshMPVStatus();
        }
    }

    async function findMPV() {
        try {
            const status = await FindMPVInPATH();
            setMPVStatus(status);
            mpvForm.setFieldsValue({path: status.path});
            message.success('已从 PATH 找到 mpv');
        } catch (error) {
            message.error(errorMessage(error));
        }
    }

    async function updateProxyForAccount(accountID: string, values: {enabled: boolean; url: string}) {
        const updated = await UpdateAccountProxy(account.UpdateProxyRequest.createFrom({
            accountId: accountID,
            proxy: {enabled: values.enabled, url: values.url ?? ''},
        }));
        setAccounts((items) => items.map((item) => item.id === updated.id ? updated : item));
        setActiveAccount((current) => current?.id === updated.id ? updated : current);
        return updated;
    }

    async function saveProxy(values: {enabled: boolean; url: string}) {
        if (!activeAccount) return;
        try {
            await updateProxyForAccount(activeAccount.id, values);
            message.success('代理配置已保存');
        } catch (error) {
            message.error(errorMessage(error));
        }
    }

    function openAccountProxy(item: account.PublicAccount) {
        setProxyEditingAccount(item);
        accountProxyForm.setFieldsValue({
            enabled: item.proxy?.enabled ?? false,
            url: item.proxy?.url ?? '',
        });
    }

    async function saveAccountProxy(values: {enabled: boolean; url: string}) {
        if (!proxyEditingAccount) return;
        setSavingAccountProxy(true);
        try {
            await updateProxyForAccount(proxyEditingAccount.id, values);
            setProxyEditingAccount(null);
            message.success('代理配置已保存');
        } catch (error) {
            message.error(errorMessage(error));
        } finally {
            setSavingAccountProxy(false);
        }
    }

    async function openStats() {
        setView('stats');
        try {
            setStatsSummary(await GetStatsSummary());
        } catch (error) {
            message.error(errorMessage(error));
        }
    }

    const page = renderPage();
    return (
        <Layout className="app-shell">
            {view !== 'login' && view !== 'loading' && (
                <nav className="side-nav">
                    <div className="mini-brand"><MonitorPlay size={22}/></div>
                    <Button type={view === 'library' ? 'primary' : 'text'} icon={<Library size={18}/>} onClick={() => setView('library')}/>
                    <Button type={view === 'accounts' ? 'primary' : 'text'} icon={<UserRound size={18}/>} onClick={() => setView(accounts.length > 0 ? 'accounts' : 'login')}/>
                    <Button type={view === 'stats' ? 'primary' : 'text'} icon={<BarChart3 size={18}/>} onClick={openStats}/>
                    <Button type={view === 'settings' ? 'primary' : 'text'} icon={<Settings size={18}/>} onClick={() => setView('settings')}/>
                </nav>
            )}
            {page}
            <Modal
                title={proxyEditingAccount ? `编辑代理 · ${proxyEditingAccount.displayName}` : '编辑代理'}
                open={Boolean(proxyEditingAccount)}
                okText="保存"
                cancelText="取消"
                confirmLoading={savingAccountProxy}
                onOk={() => accountProxyForm.submit()}
                onCancel={() => setProxyEditingAccount(null)}
            >
                <Form form={accountProxyForm} layout="vertical" onFinish={saveAccountProxy} initialValues={{enabled: false, url: ''}}>
                    <Form.Item name="enabled" label="启用代理" valuePropName="checked"><Switch/></Form.Item>
                    <Form.Item name="url" label="HTTP / HTTPS 代理" rules={accountProxyEnabled ? [{required: true, message: '请输入代理地址'}, {validator: validateProxy}] : [{validator: (_, value) => !value ? Promise.resolve() : validateProxy(_, value)}]}>
                        <Input placeholder="http://127.0.0.1:7890" disabled={!accountProxyEnabled}/>
                    </Form.Item>
                </Form>
            </Modal>
        </Layout>
    );

    function renderPage() {
        if (view === 'loading') return <div className="center-stage"><Spin size="large"/></div>;
        if (view === 'login') return <LoginView form={loginForm} hasAccounts={accounts.length > 0} onBack={() => setView(accounts.length > 0 ? 'accounts' : 'login')} onGuest={enterGuestLibrary} onSubmit={submitLogin}/>;
        if (view === 'accounts') return <AccountsView accounts={filteredAccounts} query={accountQuery} loading={loadingAccounts} selectingAccountID={selectingAccountID} onQuery={setAccountQuery} onAdd={() => openLogin()} onGuest={enterGuestLibrary} onSelect={selectAccount} onEditProxy={openAccountProxy} onDelete={deleteAccount}/>;
        if (view === 'category') return <CategoryView library={selectedLibrary} items={categoryItems} total={categoryTotal} page={categoryPage} loading={categoryLoading} sort={categorySort} order={categoryOrder} filter={categoryFilter} search={categorySearch} onBack={() => setView('library')} onOpen={openDetail} onPage={setCategoryPage} onSort={setCategorySort} onOrder={setCategoryOrder} onFilter={setCategoryFilter} onSearch={setCategorySearch} onReload={loadCategory}/>;
        if (view === 'detail') return <DetailView detail={detail} loading={detailLoading} mediaSource={selectedMediaSource} onMediaSource={setSelectedMediaSource} onBack={() => selectedLibrary ? setView('category') : setView('library')} onPlay={startPlayback} onPlayItem={(item) => startItemPlayback(item)} onOpenRelated={openDetail}/>;
        if (view === 'settings') return <SettingsView form={mpvForm} status={mpvStatus} account={activeAccount} onSaveMPV={saveMPVPath} onFindMPV={findMPV} onSaveProxy={saveProxy}/>;
        if (view === 'stats') return <StatsView summary={statsSummary} onRefresh={openStats}/>;
        return <LibraryView account={activeAccount} libraries={libraries} continueItems={continueItems} error={libraryError} onLogin={() => openLogin()} onAccounts={() => setView(accounts.length > 0 ? 'accounts' : 'login')} onLibrary={openLibrary} onItem={openDetail}/>;
    }
}

function LoginView({form, hasAccounts, onBack, onGuest, onSubmit}: {
    form: ReturnType<typeof Form.useForm<LoginFormValues>>[0];
    hasAccounts: boolean;
    onBack: () => void;
    onGuest: () => void;
    onSubmit: (values: LoginFormValues) => Promise<void>;
}) {
    const selectedType = Form.useWatch('type', form) ?? 'Emby';
    const autoLogin = Form.useWatch('autoLogin', form);
    const proxyEnabled = Form.useWatch('proxyEnabled', form);
    useEffect(() => {
        form.setFieldsValue({type: 'Emby', rememberPassword: true, autoLogin: false, proxyEnabled: false});
    }, [form]);
    useEffect(() => {
        if (autoLogin) form.setFieldValue('rememberPassword', true);
    }, [autoLogin, form]);

    return (
        <Layout.Content className="login-layout">
            <section className="login-copy">
                <div className="brand-mark"><MonitorPlay size={28}/></div>
                <Typography.Title level={1}>vibeEmbyPlayer</Typography.Title>
                <Typography.Paragraph>连接 Emby，浏览媒体库，并通过 Go 后端转发给 mpv 播放。</Typography.Paragraph>
                <Space wrap><Tag color="geekblue">Wails</Tag><Tag color="cyan">React</Tag><Tag color="green">mpv IPC</Tag></Space>
            </section>
            <Card className="login-panel" title="登录数据源">
                <Form form={form} layout="vertical" requiredMark={false} onFinish={onSubmit} initialValues={{type: 'Emby', rememberPassword: true, autoLogin: false, proxyEnabled: false}}>
                    <Form.Item name="type" label="Type"><Select options={sourceTypes}/></Form.Item>
                    {selectedType !== 'Emby' && <Alert type="info" showIcon message={`${selectedType} 暂未支持`}/>}
                    <Form.Item name="endpoint" label="Endpoint" rules={[{required: true, message: '请输入 Endpoint'}, {validator: validateEndpoint}]}>
                        <Input placeholder="https://emby.example.com:8096" disabled={selectedType !== 'Emby'}/>
                    </Form.Item>
                    <Form.Item name="username" label="用户名" rules={[{required: true, message: '请输入用户名'}]}><Input disabled={selectedType !== 'Emby'}/></Form.Item>
                    <Form.Item name="password" label="密码" rules={[{required: true, message: '请输入密码'}]}><Input.Password disabled={selectedType !== 'Emby'}/></Form.Item>
                    <Form.Item name="displayName" label="账号别名"><Input placeholder="默认使用 用户名 + Endpoint" disabled={selectedType !== 'Emby'}/></Form.Item>
                    <Space className="checkbox-row" align="start">
                        <Form.Item name="rememberPassword" valuePropName="checked"><Checkbox disabled={autoLogin || selectedType !== 'Emby'}>记住密码</Checkbox></Form.Item>
                        <Form.Item name="autoLogin" valuePropName="checked"><Checkbox disabled={selectedType !== 'Emby'}>自动登录</Checkbox></Form.Item>
                    </Space>
                    <Card size="small" title="账号代理" className="inline-panel">
                        <Form.Item name="proxyEnabled" valuePropName="checked"><Switch checkedChildren="启用" unCheckedChildren="关闭"/></Form.Item>
                        <Form.Item name="proxyUrl" label="HTTP / HTTPS 代理" rules={proxyEnabled ? [{required: true, message: '请输入代理地址'}, {validator: validateProxy}] : []}>
                            <Input placeholder="http://127.0.0.1:7890" disabled={!proxyEnabled}/>
                        </Form.Item>
                    </Card>
                    <Space className="form-actions" wrap>
                        <Button type="primary" htmlType="submit" icon={<LogIn size={16}/>} disabled={selectedType !== 'Emby'}>登录</Button>
                        <Button onClick={onGuest}>不登录直接进入</Button>
                        {hasAccounts && <Button onClick={onBack}>返回账号选择</Button>}
                    </Space>
                </Form>
            </Card>
        </Layout.Content>
    );
}

function AccountsView({accounts, query, loading, selectingAccountID, onQuery, onAdd, onGuest, onSelect, onEditProxy, onDelete}: {
    accounts: account.PublicAccount[];
    query: string;
    loading: boolean;
    selectingAccountID: string;
    onQuery: (value: string) => void;
    onAdd: () => void;
    onGuest: () => void;
    onSelect: (item: account.PublicAccount) => void;
    onEditProxy: (item: account.PublicAccount) => void;
    onDelete: (item: account.PublicAccount) => void;
}) {
    return (
        <Layout.Content className="page-layout">
            <header className="section-header">
                <div><Typography.Title level={2}>选择账号</Typography.Title><Typography.Text type="secondary">每次启动都先选择账号。</Typography.Text></div>
                <Space wrap><Button icon={<Plus size={16}/>} type="primary" onClick={onAdd}>添加账号</Button><Button onClick={onGuest}>不登录进入</Button></Space>
            </header>
            <Input className="account-search" size="large" value={query} onChange={(event) => onQuery(event.target.value)} placeholder="搜索账号、Endpoint 或服务器" prefix={<Search size={18}/>}/>
            <List loading={loading} className="account-list" grid={{gutter: 16, xs: 1, sm: 1, md: 2, lg: 2, xl: 3}} dataSource={accounts} locale={{emptyText: <Empty description="没有匹配的账号"/>}} renderItem={(item) => (
                <List.Item>
                    <Card className="account-card">
                        <div className="account-card-head"><Avatar size={44} icon={<UserRound size={22}/>}/><div className="account-title"><Typography.Text strong>{item.displayName}</Typography.Text><Typography.Text type="secondary">{item.endpoint}</Typography.Text></div></div>
                        <Space className="account-tags" wrap><Tag>{item.type}</Tag>{item.autoLogin && <Tag color="green">自动登录</Tag>}{item.proxy?.enabled && <Tag color="purple">代理</Tag>}</Space>
                        <div className="account-actions">
                            <Button type="primary" icon={<ArrowRight size={16}/>} loading={selectingAccountID === item.id} onClick={() => onSelect(item)}>进入</Button>
                            <Space size={8}>
                                <Button icon={<Settings size={16}/>} onClick={() => onEditProxy(item)}>编辑代理</Button>
                                <Button danger icon={<Trash2 size={16}/>} onClick={() => onDelete(item)}/>
                            </Space>
                        </div>
                    </Card>
                </List.Item>
            )}/>
        </Layout.Content>
    );
}

function LibraryView({account, libraries, continueItems, error, onLogin, onAccounts, onLibrary, onItem}: {
    account: account.PublicAccount | null;
    libraries: emby.Library[];
    continueItems: emby.ItemSummary[];
    error: string;
    onLogin: () => void;
    onAccounts: () => void;
    onLibrary: (library: emby.Library) => void;
    onItem: (item: emby.ItemSummary) => void;
}) {
    return (
        <Layout.Content className="page-layout">
            <header className="section-header">
                <div><Typography.Title level={2}>媒体库</Typography.Title><Typography.Text type="secondary">{account ? `${account.displayName} · ${account.endpoint}` : '未登录状态'}</Typography.Text></div>
                <Space wrap><Button onClick={onAccounts}>账号</Button><Button type="primary" icon={<LogIn size={16}/>} onClick={onLogin}>登录</Button></Space>
            </header>
            {!account && <Alert className="library-alert" type="info" showIcon message="请登录以查看媒体库" description="当前是未登录进入模式。" action={<Button type="primary" onClick={onLogin}>去登录</Button>}/>}
            {error && <Alert className="library-alert" type="warning" showIcon message="媒体库拉取失败" description={error}/>}
            <section className="library-section">
                <Subhead title="继续观看" desc="来自 Emby Server 的 Resume 数据。"/>
                {continueItems.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无继续观看"/> : <ContinueCarousel items={continueItems} onOpen={onItem}/>}
            </section>
            <section className="library-section">
                <Subhead title="服务器分类" desc="点击分类进入分页列表。"/>
                {libraries.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={account ? '暂无媒体库数据' : '登录后展示媒体库分类'}/> : (
                    <div className="library-grid">{libraries.map((library) => <Card key={library.id} hoverable className="library-card" onClick={() => onLibrary(library)}><div className="library-icon"><Database size={22}/></div><Typography.Text strong>{library.name}</Typography.Text><Typography.Text type="secondary">{library.collectionType || library.type || 'Library'}</Typography.Text></Card>)}</div>
                )}
            </section>
        </Layout.Content>
    );
}

function CategoryView({library, items, total, page, loading, sort, order, filter, search, onBack, onOpen, onPage, onSort, onOrder, onFilter, onSearch, onReload}: {
    library: emby.Library | null;
    items: emby.ItemSummary[];
    total: number;
    page: number;
    loading: boolean;
    sort: string;
    order: string;
    filter: string;
    search: string;
    onBack: () => void;
    onOpen: (item: emby.ItemSummary) => void;
    onPage: (page: number) => void;
    onSort: (value: string) => void;
    onOrder: (value: string) => void;
    onFilter: (value: string) => void;
    onSearch: (value: string) => void;
    onReload: () => void;
}) {
    return (
        <Layout.Content className="page-layout">
            <Button icon={<ArrowLeft size={16}/>} onClick={onBack}>返回媒体库</Button>
            <header className="section-header compact"><div><Typography.Title level={2}>{library?.name || '分类'}</Typography.Title><Typography.Text type="secondary">共 {total} 个条目</Typography.Text></div></header>
            <Space wrap className="toolbar">
                <Input value={search} onChange={(event) => onSearch(event.target.value)} onPressEnter={onReload} placeholder="搜索标题" prefix={<Search size={16}/>}/>
                <Select value={sort} options={sortOptions} onChange={onSort}/>
                <Select value={order} options={[{label: '升序', value: 'Ascending'}, {label: '降序', value: 'Descending'}]} onChange={onOrder}/>
                <Select value={filter} options={filterOptions} onChange={onFilter}/>
                <Button onClick={onReload}>应用</Button>
            </Space>
            {loading ? <div className="center-stage small"><Spin/></div> : <MediaGrid items={items} onOpen={onOpen} variant="library"/>}
            <Pagination className="pager" current={page} pageSize={24} total={total} onChange={onPage} showSizeChanger={false}/>
        </Layout.Content>
    );
}

function DetailView({detail, loading, mediaSource, onMediaSource, onBack, onPlay, onPlayItem, onOpenRelated}: {
    detail: emby.ItemDetail | null;
    loading: boolean;
    mediaSource: string;
    onMediaSource: (value: string) => void;
    onBack: () => void;
    onPlay: () => void;
    onPlayItem: (item: emby.ItemSummary) => void;
    onOpenRelated: (item: emby.ItemSummary) => void;
}) {
    const [expandedEpisodes, setExpandedEpisodes] = useState<Record<string, boolean>>({});
    useEffect(() => {
        setExpandedEpisodes({});
    }, [detail?.id]);

    if (loading) return <div className="center-stage"><Spin size="large"/></div>;
    if (!detail) return <Layout.Content className="page-layout"><Button onClick={onBack}>返回</Button><Empty description="没有详情"/></Layout.Content>;
    return (
        <Layout.Content className="page-layout">
            <Button icon={<ArrowLeft size={16}/>} onClick={onBack}>返回</Button>
            <section className="detail-hero" style={{backgroundImage: detail.backdropUrl ? `linear-gradient(90deg, rgba(8,14,24,.9), rgba(8,14,24,.45)), url(${detail.backdropUrl})` : undefined}}>
                <div className="poster">{detail.imageUrl ? <Image src={detail.imageUrl} preview={false}/> : <Film size={42}/>}</div>
                <div className="detail-copy">
                    <Typography.Title level={1}>{detail.name}</Typography.Title>
                    <Space wrap>{detail.productionYear ? <Tag>{detail.productionYear}</Tag> : null}{detail.runTimeTicks ? <Tag>{formatTicks(detail.runTimeTicks)}</Tag> : null}{detail.communityRating ? <Tag color="gold">评分 {detail.communityRating}</Tag> : null}</Space>
                    <Typography.Paragraph>{detail.overview || '暂无简介'}</Typography.Paragraph>
                    <Space wrap>
                        <Select className="source-select" value={mediaSource} onChange={onMediaSource} options={(detail.mediaSources ?? []).map((source) => ({label: sourceLabel(source), value: source.id}))}/>
                        <Button type="primary" icon={<Play size={16}/>} onClick={onPlay}>播放</Button>
                    </Space>
                </div>
            </section>
            {detail.genres?.length ? <Space wrap className="tag-row">{detail.genres.map((genre) => <Tag key={genre}>{genre}</Tag>)}</Space> : null}
            <section className="library-section">
                <Subhead title="演职人员" desc={detail.people?.length ? `${detail.people.length} 位相关人员` : '暂无演职人员信息'}/>
                {detail.people?.length ? (
                    <div className="people-row">
                        {detail.people.slice(0, 12).map((person) => (
                            <div className="person-card" key={`${person.id}-${person.role || person.type}`}>
                                <Avatar size={54} src={person.imageUrl} icon={<UserRound size={24}/>}/>
                                <Typography.Text strong>{person.name}</Typography.Text>
                                <Typography.Text type="secondary">{person.role || person.type || '演职人员'}</Typography.Text>
                            </div>
                        ))}
                    </div>
                ) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无演职人员信息"/>}
            </section>
            {detail.seasons?.length ? (
                <section className="library-section">
                    <Subhead title="季 / 集" desc={`${detail.seasons.length} 季，${detail.episodes?.length ?? 0} 集`}/>
                    <Tabs items={detail.seasons.map((season) => ({
                        key: season.id,
                        label: season.name,
                        children: (
                            <List
                                className="episode-list"
                                dataSource={(detail.episodes ?? []).filter((episode) => episode.seasonId === season.id)}
                                renderItem={(episode) => (
                                    <List.Item className="episode-item">
                                        <div className="episode-row">
                                            <div className="episode-copy" onClick={() => onOpenRelated(episode)}>
                                                <Typography.Text strong>{episodeTitle(episode)}</Typography.Text>
                                                <Typography.Text type="secondary">{formatTicks(episode.runTimeTicks || 0) || '未知时长'}</Typography.Text>
                                                <Typography.Paragraph className={expandedEpisodes[episode.id] ? 'episode-overview expanded' : 'episode-overview'}>
                                                    {episode.overview || '暂无简介'}
                                                </Typography.Paragraph>
                                            </div>
                                            <Space className="episode-actions" wrap>
                                                <Button onClick={() => setExpandedEpisodes((items) => ({...items, [episode.id]: !items[episode.id]}))}>
                                                    {expandedEpisodes[episode.id] ? '收起简介' : '显示全部简介'}
                                                </Button>
                                                <Button type="primary" icon={<Play size={16}/>} onClick={() => onPlayItem(episode)}>播放</Button>
                                            </Space>
                                        </div>
                                    </List.Item>
                                )}
                            />
                        ),
                    }))}/>
                </section>
            ) : null}
            {detail.similarItems?.length ? (
                <section className="library-section">
                    <Subhead title="类似作品" desc="来自 Emby Server 的相关推荐"/>
                    <MediaGrid items={detail.similarItems} onOpen={onOpenRelated}/>
                </section>
            ) : null}
        </Layout.Content>
    );
}

function SettingsView({form, status, account, onSaveMPV, onFindMPV, onSaveProxy}: {
    form: ReturnType<typeof Form.useForm<{path: string}>>[0];
    status: settings.MPVStatus | null;
    account: account.PublicAccount | null;
    onSaveMPV: (values: {path: string}) => Promise<void>;
    onFindMPV: () => Promise<void>;
    onSaveProxy: (values: {enabled: boolean; url: string}) => Promise<void>;
}) {
    const [proxyForm] = Form.useForm<{enabled: boolean; url: string}>();
    useEffect(() => {
        proxyForm.setFieldsValue({enabled: account?.proxy?.enabled ?? false, url: account?.proxy?.url ?? ''});
    }, [account?.id]);
    return (
        <Layout.Content className="page-layout">
            <Typography.Title level={2}>设置</Typography.Title>
            <div className="settings-grid">
                <Card title="mpv 路径">
                    <Form form={form} layout="vertical" onFinish={onSaveMPV}>
                        <Form.Item name="path" label="mpv 可执行文件路径" rules={[{required: true, message: '请输入 mpv 路径'}]}><Input placeholder="C:\\tools\\mpv\\mpv.exe"/></Form.Item>
                        <Space wrap><Button type="primary" htmlType="submit" icon={<HardDrive size={16}/>}>保存并检测</Button><Button onClick={onFindMPV}>从 PATH 查找</Button></Space>
                    </Form>
                    <Alert className="settings-alert" type={status?.found ? 'success' : 'warning'} showIcon message={status?.found ? status.version : 'mpv 不可用'} description={status?.found ? status.path : status?.error || '请配置 mpv 路径'}/>
                </Card>
                <Card title="当前账号代理">
                    {account ? <Form form={proxyForm} layout="vertical" onFinish={onSaveProxy}>
                        <Form.Item name="enabled" label="启用代理" valuePropName="checked"><Switch/></Form.Item>
                        <Form.Item name="url" label="HTTP / HTTPS 代理" rules={[{validator: (_, value) => !value ? Promise.resolve() : validateProxy(_, value)}]}><Input placeholder="http://127.0.0.1:7890"/></Form.Item>
                        <Button type="primary" htmlType="submit">保存代理</Button>
                    </Form> : <Empty description="选择账号后配置代理"/>}
                </Card>
            </div>
        </Layout.Content>
    );
}

function StatsView({summary, onRefresh}: {summary: stats.Summary | null; onRefresh: () => Promise<void>}) {
    return (
        <Layout.Content className="page-layout">
            <header className="section-header"><div><Typography.Title level={2}>统计</Typography.Title><Typography.Text type="secondary">数据来自 Go 本地转发代理和 Player Service。</Typography.Text></div><Button onClick={onRefresh}>刷新</Button></header>
            <div className="stats-grid">
                <Card><Statistic title="总流量" value={formatBytes(summary?.totalBytes ?? 0)}/></Card>
                <Card><Statistic title="观看时间" value={formatSeconds(summary?.totalSeconds ?? 0)}/></Card>
                <Card><Statistic title="播放会话" value={summary?.totalSessions ?? 0}/></Card>
            </div>
            <Card title="最近播放会话" className="table-card">
                <Table rowKey="id" pagination={false} dataSource={summary?.recentSessions ?? []} columns={[
                    {title: '媒体', dataIndex: 'itemName'},
                    {title: '时长', dataIndex: 'durationSeconds', render: (value) => formatSeconds(value)},
                    {title: '流量', dataIndex: 'bytesTransferred', render: (value) => formatBytes(value)},
                    {title: '开始时间', dataIndex: 'startedAt'},
                ]}/>
            </Card>
        </Layout.Content>
    );
}

function ContinueCarousel({items, onOpen}: {items: emby.ItemSummary[]; onOpen: (item: emby.ItemSummary) => void}) {
    const rowRef = useRef<HTMLDivElement>(null);
    const scrollByCard = (direction: -1 | 1) => {
        rowRef.current?.scrollBy({left: direction * 520, behavior: 'smooth'});
    };
    return (
        <div className="continue-carousel">
            <Button className="carousel-button" shape="circle" icon={<ArrowLeft size={16}/>} onClick={() => scrollByCard(-1)} aria-label="向左滚动继续观看"/>
            <div className="continue-row" ref={rowRef}>
                {items.map((item) => <MediaCard key={item.id} item={item} onOpen={onOpen} variant="continue"/>)}
            </div>
            <Button className="carousel-button" shape="circle" icon={<ArrowRight size={16}/>} onClick={() => scrollByCard(1)} aria-label="向右滚动继续观看"/>
        </div>
    );
}

function MediaGrid({items, onOpen, variant}: {items: emby.ItemSummary[]; onOpen: (item: emby.ItemSummary) => void; variant?: 'library'}) {
    if (items.length === 0) return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无内容"/>;
    return <div className="media-grid">{items.map((item) => <MediaCard key={item.id} item={item} onOpen={onOpen} variant={variant}/>)}</div>;
}

function MediaCard({item, onOpen, variant}: {item: emby.ItemSummary; onOpen: (item: emby.ItemSummary) => void; variant?: 'continue' | 'library'}) {
    const isContinue = variant === 'continue';
    return (
        <Card
            hoverable
            className={`media-card${isContinue ? ' continue-card' : ''}`}
            cover={<MediaPoster src={item.imageUrl} alt={mediaDisplayTitle(item)} portrait={isContinue}/>}
            onClick={() => onOpen(item)}
        >
            <Typography.Text strong className="media-title">{mediaDisplayTitle(item)}</Typography.Text>
            {variant !== 'library' ? <Typography.Text type="secondary" className="media-subtitle">{mediaSubtitle(item)}</Typography.Text> : null}
            {isContinue ? <Typography.Text type="secondary" className="media-progress">{continueProgressText(item)}</Typography.Text> : null}
        </Card>
    );
}

function MediaPoster({src, alt, portrait}: {src?: string; alt: string; portrait?: boolean}) {
    const [loading, setLoading] = useState(Boolean(src));
    const [failed, setFailed] = useState(false);
    useEffect(() => {
        setLoading(Boolean(src));
        setFailed(false);
    }, [src]);
    const showImage = Boolean(src) && !failed;
    return (
        <div className={`media-poster${portrait ? ' media-poster-portrait' : ''}`}>
            {showImage ? <img src={src} alt={alt} onLoad={() => setLoading(false)} onError={() => {
                setLoading(false);
                setFailed(true);
            }}/> : <div className="media-cover"><Film size={32}/></div>}
            {loading ? <div className="poster-loading"><Spin size="small"/></div> : null}
        </div>
    );
}

function Subhead({title, desc}: {title: string; desc: string}) {
    return <div className="subhead"><Typography.Title level={3}>{title}</Typography.Title><Typography.Text type="secondary">{desc}</Typography.Text></div>;
}

function validateEndpoint(_: unknown, value: string) {
    if (!value) return Promise.resolve();
    try {
        const parsed = new URL(value);
        if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return Promise.reject(new Error('必须以 http:// 或 https:// 开头'));
        if (!parsed.host) return Promise.reject(new Error('URL 需要包含主机名'));
        return Promise.resolve();
    } catch {
        return Promise.reject(new Error('请输入有效 URL'));
    }
}

function validateProxy(_: unknown, value: string) {
    if (!value) return Promise.resolve();
    try {
        const parsed = new URL(value);
        if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return Promise.reject(new Error('代理只支持 HTTP / HTTPS'));
        if (parsed.username || parsed.password) return Promise.reject(new Error('第一阶段不支持代理用户名密码'));
        return Promise.resolve();
    } catch {
        return Promise.reject(new Error('请输入有效代理 URL'));
    }
}

function sourceLabel(source: emby.MediaSource) {
    const resolution = source.width && source.height ? `${source.width}x${source.height}` : '默认清晰度';
    const bitrate = source.bitrate ? `${Math.round(source.bitrate / 1000)} kbps` : '';
    return [source.name || source.id, resolution, bitrate].filter(Boolean).join(' · ');
}

function mediaDisplayTitle(item: emby.ItemSummary) {
    return item.seriesName || item.name;
}

function mediaSubtitle(item: emby.ItemSummary) {
    if (item.type === 'Episode') {
        return [seasonEpisodeText(item), item.name].filter(Boolean).join(' · ');
    }
    if (item.type === 'Season') return item.name;
    return `${item.productionYear || item.type || '媒体'}`;
}

function continueProgressText(item: emby.ItemSummary) {
    const parts = [];
    if (item.type === 'Episode') parts.push(`看到 ${seasonEpisodeText(item)}`);
    if (item.playbackPositionTicks) parts.push(formatTicks(item.playbackPositionTicks));
    return parts.length > 0 ? parts.join(' · ') : '可继续观看';
}

function seasonEpisodeText(item: emby.ItemSummary) {
    const season = item.parentIndexNumber ? `第 ${item.parentIndexNumber} 季` : '';
    const episode = item.indexNumber ? `第 ${item.indexNumber} 集` : '';
    return [season, episode].filter(Boolean).join(' ');
}

function episodeTitle(item: emby.ItemSummary) {
    const prefix = seasonEpisodeText(item);
    return [prefix, item.name].filter(Boolean).join(' · ');
}

function formatTicks(ticks: number) {
    if (!ticks) return '';
    return formatSeconds(Math.round(ticks / 10000000));
}

function formatSeconds(seconds: number) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    if (h > 0) return `${h}h ${m}m`;
    return `${m}m`;
}

function formatBytes(bytes: number) {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
    return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`;
}

function errorMessage(error: unknown) {
    if (error instanceof Error) return error.message;
    if (typeof error === 'string') return error;
    return '操作失败';
}

function App() {
    return (
        <ConfigProvider theme={{algorithm: theme.defaultAlgorithm, token: {colorPrimary: '#1677ff', borderRadius: 6, fontFamily: 'Inter, "Segoe UI", sans-serif'}}}>
            <AntApp><Shell/></AntApp>
        </ConfigProvider>
    );
}

export default App;
