import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { isMobile as isMobileDevice } from 'react-device-detect';
import { api, clearAuthToken, setAuthToken } from './api';
import type { AuditLog, CartItem, DailySummary, Order, Product, User } from './types';

const BORDE = [8000, 12000, 15000, 17000, 20000];
const CATS = ['Todo', 'Tradicionales', 'Especiales', 'Súper Especiales', 'Lasañas', 'Calzones', 'Bebidas'];

const STATUS_LABELS: Record<string, string> = {
  pending: '🍳 En cocina',
  ready: '✅ Listo',
  delivered: '📦 Entregado',
};

const STATUS_NEXT: Record<string, string> = {
  pending: 'ready',
  ready: 'delivered',
  delivered: 'pending',
};

const STATUS_ACTION: Record<string, string> = {
  pending: '✅ Listo',
  ready: '📦 Entregado',
  delivered: '↩️ Reabrir',
};

const cop = (n: number) => '$' + Math.round(n).toLocaleString('es-CO');
const calcUnit = (p: Product, si: number, b: boolean) => p.sizes[si].price + (b && p.borde ? (BORDE[si] || 0) : 0);
const localDateKey = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

type Mode = 'pc' | 'mob';
type QFilter = 'all' | 'pending' | 'ready' | 'delivered';

type ModalState =
  | { type: 'none' }
  | { type: 'ticket'; order: Order }
  | { type: 'excel'; summary: DailySummary }
  | { type: 'qr' }
  | { type: 'products' }
  | { type: 'audit' };

export default function App() {
  const [user, setUser] = useState<User | null>(() => {
    try {
      const raw = localStorage.getItem('mp_user');
      if (!raw) return null;
      const parsed = JSON.parse(raw) as User;
      // Sesiones antiguas (sin token) deben volver a iniciar sesión.
      if (!parsed?.token || !localStorage.getItem('mp_token')) {
        localStorage.removeItem('mp_user');
        localStorage.removeItem('mp_token');
        return null;
      }
      return parsed;
    } catch {
      return null;
    }
  });
  const [hasUsers, setHasUsers] = useState<boolean | null>(null);
  const [loginUser, setLoginUser] = useState('');
  const [loginPass, setLoginPass] = useState('');
  const [loginError, setLoginError] = useState('');
  const [loginLoading, setLoginLoading] = useState(false);
  const [setupUser, setSetupUser] = useState('');
  const [setupPass, setSetupPass] = useState('');
  const [setupError, setSetupError] = useState('');
  const [setupLoading, setSetupLoading] = useState(false);
  const [mode, setMode] = useState<Mode>(() => (isMobileDevice ? 'mob' : 'pc'));
  const [theme, setTheme] = useState<'dark' | 'light'>('dark');

  useEffect(() => {
    if (isMobileDevice) { setMode('mob'); return; }
    if (user?.role === 'admin') { setMode('pc'); return; }
    setMode('mob');
  }, [user]);
  const [products, setProducts] = useState<Product[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [summary, setSummary] = useState<DailySummary | null>(null);
  const [cat, setCat] = useState('Todo');
  const [qFilter, setQFilter] = useState<QFilter>('all');
  const [orderSearch, setOrderSearch] = useState('');
  const [search, setSearch] = useState('');
  const [selSize, setSelSize] = useState<Record<string, number>>({});
  const [selBorde, setSelBorde] = useState<Record<string, boolean>>({});
  const [cart, setCart] = useState<CartItem[]>([]);
  const [editingOrderId, setEditingOrderId] = useState<number | null>(null);
  const [delivery, setDelivery] = useState('Domicilio');
  const [pay, setPay] = useState('Efectivo');
  const [client, setClient] = useState('');
  const [addr, setAddr] = useState('');
  const [mobSheet, setMobSheet] = useState(false);
  const [mobTab, setMobTab] = useState<'menu' | 'orders'>('menu');
  const [modal, setModal] = useState<ModalState>({ type: 'none' });
  const [showCreateUser, setShowCreateUser] = useState(false);
  const [newUserName, setNewUserName] = useState('');
  const [newUserPass, setNewUserPass] = useState('');
  const [newUserRole, setNewUserRole] = useState('mesero');
  const [newUserAdminPass, setNewUserAdminPass] = useState('');
  const [newUserMsg, setNewUserMsg] = useState('');
  const [toast, setToast] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  useEffect(() => {
    api.authStatus()
      .then((r) => setHasUsers(r.has_users))
      .catch(() => setHasUsers(true));
  }, []);

  useEffect(() => {
    const onUnauthorized = () => {
      setUser(null);
      setOrders([]);
      setProducts([]);
      setSummary(null);
      setLoginError('La sesión expiró. Inicia sesión nuevamente.');
    };
    window.addEventListener('mp:unauthorized', onUnauthorized);
    return () => window.removeEventListener('mp:unauthorized', onUnauthorized);
  }, []);

  const loadAll = async () => {
    try {
      setLoading(true);
      const [p, o, s] = await Promise.all([api.getProducts(), api.getOrders(), api.getSummary()]);
      setProducts(p || []);
      setOrders(o || []);
      setSummary(s);
      setError('');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Error cargando datos');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!user) return;
    loadAll();
    const t = setInterval(() => {
      api.getOrders().then(setOrders).catch(() => {});
      api.getSummary().then(setSummary).catch(() => {});
    }, 10000);
    return () => clearInterval(t);
  }, [user]);

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault();
    setLoginError('');
    setLoginLoading(true);
    try {
      const u = await api.login(loginUser.trim(), loginPass);
      setUser(u);
      setAuthToken(u.token);
      localStorage.setItem('mp_user', JSON.stringify(u));
      setLoginPass('');
    } catch (err) {
      setLoginError(err instanceof Error ? err.message : 'No se pudo iniciar sesión');
    } finally {
      setLoginLoading(false);
    }
  };

  const handleSetup = async (e: FormEvent) => {
    e.preventDefault();
    setSetupError('');
    setSetupLoading(true);
    try {
      const u = await api.setupAdmin(setupUser.trim(), setupPass);
      setUser(u);
      setHasUsers(true);
      setAuthToken(u.token);
      localStorage.setItem('mp_user', JSON.stringify(u));
      setSetupPass('');
    } catch (err) {
      setSetupError(err instanceof Error ? err.message : 'No se pudo crear el administrador');
    } finally {
      setSetupLoading(false);
    }
  };

  const handleLogout = () => {
    void api.logout().catch(() => {});
    setUser(null);
    clearAuthToken();
    localStorage.removeItem('mp_user');
    setCart([]);
    setOrders([]);
    setProducts([]);
    setSummary(null);
  };

  const handleCreateUser = async (e: FormEvent) => {
    e.preventDefault();
    setNewUserMsg('');
    if (!user) return;
    try {
      const created = await api.createUser({
        admin_username: user.username,
        admin_password: newUserAdminPass,
        username: newUserName.trim(),
        password: newUserPass,
        role: newUserRole,
      });
      setNewUserMsg(`Usuario ${created.username} creado (${created.role})`);
      setNewUserName('');
      setNewUserPass('');
      setNewUserAdminPass('');
      setNewUserRole('mesero');
    } catch (err) {
      setNewUserMsg(err instanceof Error ? err.message : 'No se pudo crear el usuario');
    }
  };

  const filteredProducts = useMemo(() => {
    const q = search.toLowerCase().trim();
    return (products || []).filter((p) => (cat === 'Todo' || p.cat === cat) && (`${p.name} ${p.desc}`).toLowerCase().includes(q));
  }, [products, cat, search]);

  const cartTotal = cart.reduce((s, c) => s + c.unit * c.qty, 0);
  const cartCount = cart.reduce((s, c) => s + c.qty, 0);

  const showToast = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(''), 3000);
  };

  const addToCart = (p: Product) => {
    const si = selSize[p.id] || 0;
    const b = !!selBorde[p.id] && !!p.borde;
    const key = `${p.id}-${si}-${b ? 1 : 0}`;
    const size = p.sizes[si]?.name || '';
    const unit = calcUnit(p, si, b);
    setCart((prev) => {
      const ex = prev.find((c) => c.key === key);
      if (ex) return prev.map((c) => (c.key === key ? { ...c, qty: c.qty + 1 } : c));
      return [...prev, { key, productId: p.id, name: p.name, size, borde: b, unit, qty: 1 }];
    });
  };

  const updateQty = (key: string, delta: number) => {
    setCart((prev) =>
      prev
        .map((c) => (c.key === key ? { ...c, qty: c.qty + delta } : c))
        .filter((c) => c.qty > 0),
    );
  };

  const clearCart = () => setCart([]);

  const startEditOrder = (order: Order) => {
    setEditingOrderId(order.id);
    setDelivery(order.delivery || 'Domicilio');
    setPay(order.pay || 'Efectivo');
    setClient(order.client || '');
    setAddr(order.addr || '');
    setCart((order.items || []).map((i) => ({
      key: `${i.product_id}-${i.size}-${i.borde ? 'b' : 'n'}-${Math.random()}`,
      productId: i.product_id,
      name: i.name,
      size: i.size,
      borde: !!i.borde,
      qty: i.qty,
      unit: i.qty ? i.total / i.qty : i.total,
    })));
    setMobSheet(false);
    setMobTab('menu');
  };

  const cancelEditOrder = () => {
    setEditingOrderId(null);
    setCart([]);
    setClient('');
    setAddr('');
    setDelivery('Domicilio');
    setPay('Efectivo');
  };

  const submitOrder = async (source: string) => {
    if (!cart.length) return;
    const now = new Date();
    const time = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`;
    const current = editingOrderId ? orders.find((o) => o.id === editingOrderId) : null;
    const payload = {
      user_id: user?.id ?? 1,
      time,
      source,
      delivery,
      client: client.trim() || 'Cliente Mostrador',
      addr: addr.trim(),
      pay,
      status: current?.status || 'pending',
      total: cartTotal,
      items: cart.map((c) => ({
        product_id: c.productId,
        name: c.name,
        size: c.size,
        borde: c.borde,
        qty: c.qty,
        total: c.unit * c.qty,
      })),
    };

    try {
      if (editingOrderId) {
        const updated = await api.updateOrder({ ...payload, id: editingOrderId });
        setOrders((prev) => prev.map((o) => (o.id === editingOrderId ? updated : o)));
        showToast(`✏️ Pedido #${String(updated.id).padStart(4, '0')} actualizado`);
      } else {
        const created = await api.createOrder(payload);
        setOrders((prev) => [created, ...prev]);
        showToast(`🔔 Pedido #${String(created.id).padStart(4, '0')} recibido (${source})`);
      }
      setCart([]);
      setClient('');
      setAddr('');
      setEditingOrderId(null);
      setMobSheet(false);
      await loadAll();
    } catch (e) {
      showToast(`Error: ${e instanceof Error ? e.message : 'no se pudo guardar el pedido'}`);
    }
  };

  const advanceOrderStatus = async (order: Order) => {
    const next = STATUS_NEXT[order.status] || 'pending';
    try {
      await api.updateOrderStatus(order.id, next);
      setOrders((prev) => prev.map((o) => (o.id === order.id ? { ...o, status: next } : o)));
      api.getSummary().then(setSummary).catch(() => {});
      showToast(`Pedido #${String(order.id).padStart(4, '0')}: ${STATUS_LABELS[next] || next}`);
    } catch (e) {
      showToast(`Error: ${e instanceof Error ? e.message : 'no se pudo actualizar'}`);
    }
  };

  const deleteOrder = async (order: Order) => {
    if (user?.role !== 'admin') return;
    if (!window.confirm('¿Desea eliminar este pedido?')) return;
    try {
      await api.deleteOrder(order.id);
      setOrders((prev) => prev.filter((o) => o.id !== order.id));
      api.getSummary().then(setSummary).catch(() => {});
      showToast(`🗑️ Pedido #${String(order.id).padStart(4, '0')} eliminado`);
    } catch (e) {
      showToast(`Error: ${e instanceof Error ? e.message : 'no se pudo eliminar'}`);
    }
  };

  const openExcel = async () => {
    try {
      const s = await api.getSummary();
      setSummary(s);
      setModal({ type: 'excel', summary: s });
    } catch {
      if (summary) setModal({ type: 'excel', summary });
    }
  };

  const visibleOrders = (orders || []).filter((o) => {
    if (qFilter !== 'all' && o.status !== qFilter) return false;
    const q = orderSearch.trim().toLowerCase();
    if (!q) return true;
    const hay = [
      String(o.id),
      o.client,
      o.addr,
      o.delivery,
      o.pay,
      ...(o.items || []).map((i) => `${i.name} ${i.size}`),
    ].join(' ').toLowerCase();
    return hay.includes(q);
  });
  const pendingCount = (orders || []).filter((o) => o.status === 'pending').length;
  const activeCount = (orders || []).filter((o) => o.status !== 'delivered').length;

  const daily = useMemo(() => {
    const today = localDateKey();
    const safe = (orders || []).filter((o) => (o.created_at || '').slice(0, 10) === today);
    const sums: Record<string, number> = { Efectivo: 0, Transferencia: 0, Tarjeta: 0 };
    for (const o of safe) sums[o.pay] = (sums[o.pay] || 0) + o.total;
    const grand = Object.values(sums).reduce((a, b) => a + b, 0);
    return { sums, grand };
  }, [orders]);

  if (!user) {
    if (hasUsers === null) {
      return <div className="login-wrap"><div className="login-card"><p style={{ textAlign: 'center', color: 'var(--muted)' }}>Cargando...</p></div></div>;
    }
    if (hasUsers === false) {
      return (
        <div className="login-wrap">
          <div className="login-card">
            <div className="login-brand">
              <div className="logo-txt">MARGARITA’S <span>PIZZAS</span></div>
              <p>Crea el usuario administrador principal</p>
            </div>
            <form className="login-form" onSubmit={handleSetup}>
              <div>
                <label>Usuario administrador</label>
                <input className="field" value={setupUser} onChange={(e) => setSetupUser(e.target.value)} autoComplete="username" placeholder="Ej: admin" />
              </div>
              <div>
                <label>Contraseña</label>
                <input className="field" type="password" value={setupPass} onChange={(e) => setSetupPass(e.target.value)} autoComplete="new-password" placeholder="Crea una contraseña" />
              </div>
              {setupError && <div className="login-error">{setupError}</div>}
              <button className="login-submit" type="submit" disabled={setupLoading || !setupUser.trim() || !setupPass}>
                {setupLoading ? 'Creando...' : 'Crear administrador'}
              </button>
            </form>
          </div>
        </div>
      );
    }
    return (
      <div className="login-wrap">
        <div className="login-card">
          <div className="login-brand">
            <div className="logo-txt">MARGARITA’S <span>PIZZAS</span></div>
            <p>Inicia sesión para entrar al POS</p>
          </div>
          <form className="login-form" onSubmit={handleLogin}>
            <div>
              <label>Usuario</label>
              <input className="field" value={loginUser} onChange={(e) => setLoginUser(e.target.value)} autoComplete="username" placeholder="Ej: admin" />
            </div>
            <div>
              <label>Contraseña</label>
              <input className="field" type="password" value={loginPass} onChange={(e) => setLoginPass(e.target.value)} autoComplete="current-password" placeholder="Tu contraseña" />
            </div>
            {loginError && <div className="login-error">{loginError}</div>}
            <button className="login-submit" type="submit" disabled={loginLoading || !loginUser.trim() || !loginPass}>
              {loginLoading ? 'Ingresando...' : 'Ingresar'}
            </button>
          </form>
        </div>
      </div>
    );
  }

  return (
    <>
      <header className="topbar">
        <div className="brand-mini">
          <div className="logo-txt">MARGARITA’S <span>PIZZAS</span></div>
          <span className="pill-pos">POS Local</span>
        </div>

        <div className="top-actions">
          <span className="btn-top">👤 {user?.username} ({user?.role === 'waiter' ? 'mesero' : user?.role})</span>
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setNewUserMsg(''); setShowCreateUser(true); }}>➕ Usuario</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'products' })}>🍕 Productos</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'audit' })}>📜 Auditoría</button>}
          <button className="btn-top" onClick={() => setModal({ type: 'qr' })}><span className="dot-live"></span> QR Móvil</button>
          {user?.role === 'admin' && <button className="btn-top excel" onClick={openExcel}>📊 Cierre Caja</button>}
          <button className="btn-top" onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}>🌓</button>
          <button className="btn-top" onClick={handleLogout}>Salir</button>
        </div>
      </header>

      {error && <div style={{ background: '#7a1b1b', color: '#fff', padding: '8px 16px', fontSize: 13 }}>Error: {error}</div>}

      <main className="desktop-layout" style={{ display: mode === 'pc' ? 'grid' : 'none' }}>
        <section className="panel">
          <div className="panel-head">
            <h2>🔔 PEDIDOS EN VIVO</h2>
            <span style={{ fontSize: 12, color: 'var(--muted)' }}>{pendingCount} en cocina</span>
          </div>
          <div className="queue-filters">
            {(['all', 'pending', 'ready', 'delivered'] as QFilter[]).map((f) => (
              <button key={f} className={`q-tab ${qFilter === f ? 'active' : ''}`} onClick={() => setQFilter(f)}>
                {f === 'all' ? 'Todos' : STATUS_LABELS[f] || f}
              </button>
            ))}
          </div>
          <div style={{ padding: '8px 14px 12px', display: 'flex', justifyContent: 'center' }}>
            <input className="search-input" style={{ maxWidth: 420, margin: '0 auto' }} placeholder="🔍 Buscar por nombre, ID o pizza..." value={orderSearch} onChange={(e) => setOrderSearch(e.target.value)} />
          </div>
          <div className="panel-body">
            {visibleOrders.map((o) => (
              <OrderCard key={o.id} order={o} onTicket={() => setModal({ type: 'ticket', order: o })} onToggle={() => advanceOrderStatus(o)} onEdit={() => startEditOrder(o)} onDelete={user?.role === 'admin' ? () => deleteOrder(o) : undefined} showUser={user?.role === 'admin'} />
            ))}
            {!visibleOrders.length && <p style={{ color: 'var(--muted)', fontSize: 13, textAlign: 'center', padding: 20 }}>No hay pedidos.</p>}
          </div>
        </section>

        <section className="panel">
          <div className="menu-controls">
            <div className="tabs">
              {CATS.map((c) => (
                <button key={c} className={`tab ${cat === c ? 'active' : ''}`} onClick={() => setCat(c)}>{c}</button>
              ))}
            </div>
            <input className="search-input" placeholder="🔍 Busca tu antojo..." value={search} onChange={(e) => setSearch(e.target.value)} />
          </div>
          <div className="panel-body">
            {loading ? <p style={{ color: 'var(--muted)' }}>Cargando productos...</p> : (
              <div className="menu-grid">
                {filteredProducts.map((p) => (
                  <ProductCard
                    key={p.id}
                    product={p}
                    sizeIdx={selSize[p.id] || 0}
                    borde={!!selBorde[p.id]}
                    onSize={(i) => setSelSize((s) => ({ ...s, [p.id]: i }))}
                    onBorde={() => setSelBorde((s) => ({ ...s, [p.id]: !s[p.id] }))}
                    onAdd={() => addToCart(p)}
                  />
                ))}
              </div>
            )}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>🧾 PEDIDO ACTUAL</h2>
            <button className="btn-xs" onClick={clearCart}>Vaciar</button>
          </div>
          <div className="panel-body"><CartLines cart={cart} onQty={updateQty} /></div>
          <CheckoutBox
            delivery={delivery} pay={pay} client={client} addr={addr} total={cartTotal} disabled={!cartCount}
            onDelivery={setDelivery} onPay={setPay} onClient={setClient} onAddr={setAddr}
            onSubmit={() => submitOrder('💻 Caja PC')} submitLabel={editingOrderId ? '✏️ Actualizar pedido' : '💾 Guardar pedido'}
            editingOrderId={editingOrderId} onCancelEdit={cancelEditOrder}
          />
        </section>
      </main>

      <section className="mobile-stage" style={{ display: mode === 'mob' ? 'flex' : 'none' }}>
        <div className="phone-frame">
          <div className="phone-header">
            <h3>MARGARITA’S PIZZAS</h3>
            <small>📱 Toma de Pedidos · Conectado a Caja</small>
          </div>
          <div className="queue-filters" style={{ padding: '8px 10px', borderBottom: '1px solid var(--line)' }}>
            <button className={`q-tab ${mobTab === 'menu' ? 'active' : ''}`} onClick={() => setMobTab('menu')}>🍕 Menú</button>
            <button className={`q-tab ${mobTab === 'orders' ? 'active' : ''}`} onClick={() => setMobTab('orders')}>📋 Pedidos ({activeCount})</button>
          </div>

          {mobTab === 'menu' ? (
            <>
              <div className="menu-controls" style={{ padding: '8px 10px' }}>
                <div className="tabs">
                  {CATS.map((c) => (
                    <button key={c} className={`tab ${cat === c ? 'active' : ''}`} onClick={() => setCat(c)}>{c}</button>
                  ))}
                </div>
                <input className="search-input" placeholder="🔍 Buscar..." value={search} onChange={(e) => setSearch(e.target.value)} />
              </div>
              <div className="phone-cartbar">
                <button className="phone-cartbtn" onClick={() => setMobSheet(true)}>
                  <span>Ver pedido ({cartCount})</span>
                  <span>{cop(cartTotal)}</span>
                </button>
              </div>
              <div className="panel-body" style={{ padding: 10 }}>
                <div className="phone-grid">
                  {filteredProducts.map((p) => (
                    <ProductCard
                      key={p.id}
                      product={p}
                      sizeIdx={selSize[p.id] || 0}
                      borde={!!selBorde[p.id]}
                      onSize={(i) => setSelSize((s) => ({ ...s, [p.id]: i }))}
                      onBorde={() => setSelBorde((s) => ({ ...s, [p.id]: !s[p.id] }))}
                      onAdd={() => addToCart(p)}
                    />
                  ))}
                </div>
              </div>
              <div className={`phone-sheet ${mobSheet ? 'open' : ''}`} onClick={(e) => { if (e.target === e.currentTarget) setMobSheet(false); }}>
                <div className="phone-sheet-inner">
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <h2 style={{ margin: 0, fontFamily: 'Anton, sans-serif', fontWeight: 400 }}>Confirmar Pedido</h2>
                    <button className="btn-xs" onClick={() => setMobSheet(false)}>✕</button>
                  </div>
                  <div style={{ maxHeight: 170, overflowY: 'auto' }}><CartLines cart={cart} onQty={updateQty} /></div>
                  <CheckoutBox
                    delivery={delivery} pay={pay} client={client} addr={addr} total={cartTotal} disabled={!cartCount}
                    onDelivery={setDelivery} onPay={setPay} onClient={setClient} onAddr={setAddr}
                    onSubmit={() => submitOrder('📱 Celular')} submitLabel={editingOrderId ? '✏️ Actualizar pedido' : '🚀 Enviar Pedido a Caja'}
                    editingOrderId={editingOrderId} onCancelEdit={cancelEditOrder}
                  />
                </div>
              </div>
            </>
          ) : (
            <div className="panel-body" style={{ padding: 10 }}>
              <div className="queue-filters" style={{ padding: 0, marginBottom: 8 }}>
                {(['all', 'pending', 'ready', 'delivered'] as QFilter[]).map((f) => (
                  <button key={f} className={`q-tab ${qFilter === f ? 'active' : ''}`} onClick={() => setQFilter(f)}>
                    {f === 'all' ? 'Todos' : STATUS_LABELS[f] || f}
                  </button>
                ))}
              </div>
              <div style={{ marginBottom: 10 }}>
                <input className="search-input" placeholder="🔍 Buscar por nombre, ID o pizza..." value={orderSearch} onChange={(e) => setOrderSearch(e.target.value)} />
              </div>
              {visibleOrders.map((o) => (
                <OrderCard key={o.id} order={o} onTicket={() => setModal({ type: 'ticket', order: o })} onToggle={() => advanceOrderStatus(o)} onEdit={() => startEditOrder(o)} onDelete={user?.role === 'admin' ? () => deleteOrder(o) : undefined} showUser={user?.role === 'admin'} />
              ))}
              {!visibleOrders.length && <p style={{ color: 'var(--muted)', fontSize: 13, textAlign: 'center', padding: 20 }}>No hay pedidos.</p>}
            </div>
          )}
        </div>
      </section>

      {user?.role === 'admin' && (
        <footer className="bottom-bar">
          <div className="stats-row">
            <span>VENTAS HOY: <b>{cop(summary?.total_sales ?? daily.grand)}</b> ({summary?.total_orders ?? (orders || []).length} pedidos)</span>
            <span>💵 Efectivo: <b>{cop(summary?.by_payment?.['Efectivo'] ?? daily.sums.Efectivo)}</b></span>
            <span>📲 Transf: <b>{cop(summary?.by_payment?.['Transferencia'] ?? daily.sums.Transferencia)}</b></span>
            <span>💳 Tarjeta: <b>{cop(summary?.by_payment?.['Tarjeta'] ?? daily.sums.Tarjeta)}</b></span>
          </div>
          <div style={{ color: 'var(--muted)', fontSize: 12 }}>Base de datos: <b>SQLite (margaritas.db)</b> · 100% Offline</div>
        </footer>
      )}

      {modal.type !== 'none' && (
        <div className="modal-veil open" onClick={(e) => { if (e.target === e.currentTarget) setModal({ type: 'none' }); }}>
          <div className="modal-box">
            {modal.type === 'ticket' && <TicketModal order={modal.order} onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'excel' && <ExcelModal summary={modal.summary} ordersCount={(orders || []).length} onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'qr' && <QrModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'products' && <ProductsModal products={products} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'audit' && <AuditModal onClose={() => setModal({ type: 'none' })} />}
          </div>
        </div>
      )}

      {showCreateUser && (
        <div className="modal-veil open" onClick={(e) => { if (e.target === e.currentTarget) setShowCreateUser(false); }}>
          <div className="modal-box">
            <h3>Crear usuario</h3>
            <form className="login-form" onSubmit={handleCreateUser}>
              <div>
                <label>Tu contraseña de admin</label>
                <input className="field" type="password" value={newUserAdminPass} onChange={(e) => setNewUserAdminPass(e.target.value)} placeholder="Confirma tu contraseña" />
              </div>
              <div>
                <label>Nuevo usuario</label>
                <input className="field" value={newUserName} onChange={(e) => setNewUserName(e.target.value)} placeholder="Nombre de usuario" />
              </div>
              <div>
                <label>Contraseña del nuevo usuario</label>
                <input className="field" type="password" value={newUserPass} onChange={(e) => setNewUserPass(e.target.value)} placeholder="Contraseña" />
              </div>
              <div>
                <label>Rol</label>
                <select className="field" value={newUserRole} onChange={(e) => setNewUserRole(e.target.value)}>
                  <option value="mesero">Mesero</option>
                  <option value="admin">Administrador</option>
                </select>
              </div>
              {newUserMsg && <div className="login-error" style={{ background: 'rgba(31,168,85,.15)', borderColor: 'rgba(31,168,85,.45)', color: '#7ee2a0' }}>{newUserMsg}</div>}
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
                <button type="button" className="btn-xs" onClick={() => setShowCreateUser(false)}>Cerrar</button>
                <button type="submit" className="btn-xs ok" disabled={!newUserAdminPass || !newUserName.trim() || !newUserPass}>Crear</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {toast && <div className="toast" style={{ display: 'block' }}>{toast}</div>}
    </>
  );
}

function ProductCard({ product: p, sizeIdx, borde, onSize, onBorde, onAdd }: {
  product: Product; sizeIdx: number; borde: boolean;
  onSize: (i: number) => void; onBorde: () => void; onAdd: () => void;
}) {
  const [ok, setOk] = useState(false);
  const si = Math.min(sizeIdx, p.sizes.length - 1);
  const b = borde && !!p.borde;
  const price = calcUnit(p, si, b);
  return (
    <article className={`p-card ${p.cat.includes('Súper') ? 'hot' : ''}`}>
      <div className="p-top">
        <div className="p-emoji">{p.emoji}</div>
        <div>
          <h4 className="p-name">{p.name}</h4>
          {p.tag ? <span className="p-tag">{p.tag}</span> : null}
        </div>
      </div>
      <p className="p-desc">{p.desc}</p>
      <div className="sizes">
        {p.sizes.map((s, idx) => (
          <button key={s.name + idx} className={`sz ${idx === si ? 'active' : ''}`} onClick={() => onSize(idx)}>{s.name}</button>
        ))}
      </div>
      {!!p.borde && (
        <button className={`bord-btn ${b ? 'active' : ''}`} onClick={onBorde}>
          {b ? '✓ ' : ''}Borde de queso +{cop(BORDE[si] || 0)}
        </button>
      )}
      <div className="p-buy">
        <span className="p-price">{cop(price)}</span>
        <button className={`btn-add ${ok ? 'ok' : ''}`} onClick={() => { onAdd(); setOk(true); setTimeout(() => setOk(false), 500); }}>
          {ok ? '✓' : 'Agregar'}
        </button>
      </div>
    </article>
  );
}

function CartLines({ cart, onQty }: { cart: CartItem[]; onQty: (key: string, delta: number) => void }) {
  if (!cart.length) return <p style={{ textAlign: 'center', color: 'var(--muted)', fontSize: 13, padding: '20px 0' }}>Agrega pizzas o bebidas del menú.</p>;
  return (
    <>
      {cart.map((c) => (
        <div className="cart-line" key={c.key}>
          <div>
            <b>{c.name}</b>
            <small>Tam: {c.size}{c.borde ? ' + Borde queso' : ''} · {cop(c.unit)}</small>
          </div>
          <div className="qty-ctrl">
            <button onClick={() => onQty(c.key, -1)}>-</button>
            <b>{c.qty}</b>
            <button onClick={() => onQty(c.key, 1)}>+</button>
          </div>
        </div>
      ))}
    </>
  );
}

function CheckoutBox(props: {
  delivery: string; pay: string; client: string; addr: string; total: number; disabled: boolean;
  onDelivery: (v: string) => void; onPay: (v: string) => void; onClient: (v: string) => void; onAddr: (v: string) => void;
  onSubmit: () => void; submitLabel: string;
  editingOrderId?: number | null; onCancelEdit?: () => void;
}) {
  const { delivery, pay, client, addr, total, disabled, onDelivery, onPay, onClient, onAddr, onSubmit, submitLabel, editingOrderId, onCancelEdit } = props;
  return (
    <div className="checkout-box">
      {editingOrderId ? (
        <div style={{ background: 'rgba(245,158,11,.15)', border: '1px solid rgba(245,158,11,.45)', color: '#fbbf24', padding: '8px 10px', borderRadius: 8, fontSize: 12, display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
          <span>Editando pedido #{String(editingOrderId).padStart(4, '0')}</span>
          <button className="btn-xs" onClick={onCancelEdit}>Cancelar</button>
        </div>
      ) : null}
      <div className="seg-group">
        {['Domicilio', 'Mesa', 'Recoger'].map((v) => (
          <button key={v} className={`seg-btn ${delivery === v ? 'active' : ''}`} onClick={() => onDelivery(v)}>
            {v === 'Domicilio' ? '🛵 Domicilio' : v === 'Mesa' ? '🍽️ Mesa' : '🛍️ Recoger'}
          </button>
        ))}
      </div>
      <input className="field" placeholder="Nombre cliente / # Mesa" value={client} onChange={(e) => onClient(e.target.value)} />
      <input className="field" placeholder={delivery === 'Mesa' ? 'Nota' : delivery === 'Recoger' ? 'Nota (opcional)' : 'Dirección o barrio'} value={addr} onChange={(e) => onAddr(e.target.value)} />
      <div className="seg-group">
        {['Efectivo', 'Transferencia', 'Tarjeta'].map((v) => (
          <button key={v} className={`seg-btn pay ${pay === v ? 'active' : ''}`} onClick={() => onPay(v)}>
            {v === 'Efectivo' ? '💵 Efectivo' : v === 'Transferencia' ? '📲 Transf.' : '💳 Tarjeta'}
          </button>
        ))}
      </div>
      <div className="total-row">
        <span>TOTAL</span>
        <span className="big-num">{cop(total)}</span>
      </div>
      <button className="btn-submit" disabled={disabled} onClick={onSubmit}>{submitLabel}</button>
    </div>
  );
}

function OrderCard({ order: o, onTicket, onToggle, onEdit, onDelete, showUser }: { order: Order; onTicket: () => void; onToggle: () => void; onEdit: () => void; onDelete?: () => void; showUser?: boolean }) {
  return (
    <div className={`order-card status-${o.status}`}>
      <div className="order-top">
        <span className="order-num">#{String(o.id).padStart(4, '0')}</span>
        <span className={`status-pill status-${o.status}`}>{STATUS_LABELS[o.status] || o.status}</span>
        <span className="src-badge">{o.source} · {o.time}</span>
      </div>
      <div className="order-meta">{o.delivery} · {o.client} {o.addr ? `(${o.addr})` : ''}</div>
      {showUser && o.user_name ? <div className="order-meta">👤 Mesero: {o.user_name}</div> : null}
      <div className="order-items">
        {(o.items || []).map((i, idx) => (
          <div key={idx}><span>{i.qty}x {i.name} ({i.size}){i.borde ? ' +Borde' : ''}</span><span>{cop(i.total)}</span></div>
        ))}
      </div>
      <div className="order-foot">
        <div>
          <b style={{ fontSize: 16, color: 'var(--price)' }}>{cop(o.total)}</b>{' '}
          <span className={`pay-pill pay-${o.pay}`}>{o.pay}</span>
        </div>
        <div className="order-btns">
          <button className="btn-xs" onClick={onEdit}>✏️ Editar</button>
          <button className="btn-xs" onClick={onTicket}>🖨️ Ticket</button>
          {onDelete && <button className="btn-xs" style={{ background: '#7a1b1b', color: '#fff' }} onClick={onDelete}>🗑️</button>}
          <button className={`btn-xs ${o.status !== 'delivered' ? 'ok' : ''}`} onClick={onToggle}>
            {STATUS_ACTION[o.status] || '✅ Listo'}
          </button>
        </div>
      </div>
    </div>
  );
}

function TicketModal({ order: o, onClose }: { order: Order; onClose: () => void }) {
  const handlePrint = () => {
    const itemsHtml = (o.items || []).map((i) => `
      <div class="row"><span>${i.qty}x ${i.name} (${i.size})</span><span>${cop(i.total)}</span></div>
      ${i.borde ? '<div>  + Borde de queso</div>' : ''}
    `).join('');
    const html = `<!doctype html><html><head><meta charset="utf-8"><title>Ticket #${String(o.id).padStart(4, '0')}</title>
      <style>
        body{font-family:"Courier New",monospace;padding:16px;color:#111}
        .ticket{width:280px;margin:0 auto;font-size:12px;line-height:1.35}
        .center{text-align:center} hr{border:0;border-top:1px dashed #333;margin:8px 0}
        .row{display:flex;justify-content:space-between}
        @media print{body{padding:0}.ticket{margin:0}}
      </style></head><body>
      <div class="ticket">
        <div class="center"><b>MARGARITA'S PIZZAS</b><br/>Sabanagrande, Atlántico<br/>PEDIDO #${String(o.id).padStart(4, '0')} · ${o.time}</div>
        <hr/>
        <div><b>Entrega:</b> ${o.delivery}</div>
        <div><b>Cliente:</b> ${o.client}</div>
        ${o.addr ? `<div><b>Dir/Nota:</b> ${o.addr}</div>` : ''}
        <div><b>Pago:</b> ${o.pay}</div>
        <hr/>
        ${itemsHtml}
        <hr/>
        <div class="row" style="font-size:15px"><b>TOTAL</b><b>${cop(o.total)}</b></div>
        <hr/>
        <div class="center">¡Gracias por su compra!</div>
      </div>
      <script>window.onload=()=>{window.print();}</script>
      </body></html>`;
    const w = window.open('', '_blank', 'width=360,height=600');
    if (!w) return;
    w.document.write(html);
    w.document.close();
  };

  return (
    <>
      <h3>🖨️ Vista Previa Tirilla</h3>
      <div className="ticket-paper">
        <div className="center"><b>MARGARITA&apos;S PIZZAS</b><br />Sabanagrande, Atlántico<br />PEDIDO #{String(o.id).padStart(4, '0')} · {o.time}</div>
        <hr />
        <div><b>Entrega:</b> {o.delivery}</div>
        <div><b>Cliente:</b> {o.client}</div>
        {o.addr ? <div><b>Dir/Nota:</b> {o.addr}</div> : null}
        <div><b>Pago:</b> {o.pay}</div>
        <hr />
        {(o.items || []).map((i, idx) => (
          <div key={idx}>
            <div className="row"><span>{i.qty}x {i.name} ({i.size})</span><span>{cop(i.total)}</span></div>
            {i.borde ? <div>  + Borde de queso</div> : null}
          </div>
        ))}
        <hr />
        <div className="row" style={{ fontSize: 15 }}><b>TOTAL</b><b>{cop(o.total)}</b></div>
        <hr />
        <div className="center">¡Gracias por su compra!</div>
      </div>
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <button className="btn-xs ok" onClick={handlePrint}>🖨️ Imprimir</button>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}

function ExcelModal({ summary, ordersCount, onClose }: { summary: DailySummary; ordersCount: number; onClose: () => void }) {
  const sums = summary.by_payment || {};
  const grand = summary.total_sales || 0;
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState('');

  const handleExport = async () => {
    setExporting(true);
    setExportError('');
    try {
      await api.exportCierre(summary.date);
    } catch (e) {
      setExportError(e instanceof Error ? e.message : 'No se pudo exportar');
    } finally {
      setExporting(false);
    }
  };

  return (
    <>
      <h3>📊 Cierre de Caja Diario</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Fecha: <b>{summary.date || localDateKey()}</b>
      </p>
      <table className="excel-table">
        <tbody>
          <tr><th>Método de Pago</th><th>Total Recaudado</th></tr>
          <tr><td>💵 Efectivo</td><td>{cop(sums['Efectivo'] || 0)}</td></tr>
          <tr><td>📲 Transferencia</td><td>{cop(sums['Transferencia'] || 0)}</td></tr>
          <tr><td>💳 Tarjeta</td><td>{cop(sums['Tarjeta'] || 0)}</td></tr>
          <tr><th>TOTAL DEL DÍA ({summary.total_orders || ordersCount} pedidos)</th><th>{cop(grand)}</th></tr>
        </tbody>
      </table>
      {exportError && <div className="login-error">{exportError}</div>}
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <button className="btn-xs ok" onClick={handleExport} disabled={exporting}>
          {exporting ? 'Exportando...' : '⬇️ Exportar CSV'}
        </button>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}

function ProductsModal({ products, onClose, onSaved }: { products: Product[]; onClose: () => void; onSaved: () => Promise<void> }) {
  const [selectedId, setSelectedId] = useState(products[0]?.id || '');
  const product = products.find((p) => p.id === selectedId);
  const [name, setName] = useState('');
  const [active, setActive] = useState(true);
  const [prices, setPrices] = useState<string[]>([]);
  const [message, setMessage] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!product) return;
    setName(product.name);
    setActive(product.active !== false);
    setPrices(product.sizes.map((s) => String(s.price)));
    setMessage('');
  }, [selectedId, products]);

  if (!products.length) {
    return (
      <>
        <h3>🍕 Productos</h3>
        <p style={{ color: 'var(--muted)' }}>No hay productos cargados.</p>
        <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <button className="btn-xs" onClick={onClose}>Cerrar</button>
        </div>
      </>
    );
  }

  const save = async () => {
    if (!product) return;
    setSaving(true);
    setMessage('');
    try {
      await api.updateProduct({
        ...product,
        name: name.trim(),
        active,
        sizes: product.sizes.map((size, index) => ({
          ...size,
          price: Number(prices[index]) || 0,
        })),
      });
      await onSaved();
      setMessage('✅ Producto actualizado');
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo guardar');
    } finally {
      setSaving(false);
    }
  };

  return (
    <>
      <h3>🍕 Editar producto</h3>
      <div className="login-form">
        <div>
          <label>Producto</label>
          <select className="field" value={selectedId} onChange={(e) => setSelectedId(e.target.value)}>
            {products.map((p) => (
              <option key={p.id} value={p.id}>{p.cat} · {p.name}</option>
            ))}
          </select>
        </div>
        <div>
          <label>Nombre</label>
          <input className="field" value={name} onChange={(e) => setName(e.target.value)} />
        </div>
        <div className="product-prices">
          {product?.sizes.map((size, index) => (
            <div key={size.name + index}>
              <label>{size.name}</label>
              <input
                className="field"
                type="number"
                min={0}
                value={prices[index] ?? ''}
                onChange={(e) => setPrices((prev) => prev.map((value, i) => (i === index ? e.target.value : value)))}
              />
            </div>
          ))}
        </div>
        <label style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
          Producto activo
        </label>
        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}
      </div>
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
        <button className="btn-xs ok" onClick={save} disabled={saving || !name.trim()}>
          {saving ? 'Guardando...' : '💾 Guardar cambios'}
        </button>
      </div>
    </>
  );
}

function AuditModal({ onClose }: { onClose: () => void }) {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getAudit()
      .then(setLogs)
      .catch((e) => setError(e instanceof Error ? e.message : 'No se pudo cargar la auditoría'))
      .finally(() => setLoading(false));
  }, []);

  return (
    <>
      <h3>📜 Auditoría</h3>
      {loading && <p style={{ color: 'var(--muted)' }}>Cargando...</p>}
      {error && <div className="login-error">{error}</div>}
      {!loading && !logs.length && <p style={{ color: 'var(--muted)' }}>Sin registros todavía.</p>}
      {!!logs.length && (
        <div className="audit-scroll">
          <table className="excel-table audit-table">
            <tbody>
              <tr><th>Fecha</th><th>Usuario</th><th>Acción</th><th>Detalle</th></tr>
              {logs.map((log) => (
                <tr key={log.id}>
                  <td>{log.created_at}</td>
                  <td>{log.username || '—'}</td>
                  <td>{log.action}</td>
                  <td>{log.details}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 10 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}

function QrModal({ onClose }: { onClose: () => void }) {
  const defaultUrl = window.location.origin;
  const [url, setUrl] = useState(defaultUrl);
  const [loadingIp, setLoadingIp] = useState(true);
  const isLocal = /localhost|127\.0\.0\.1/i.test(url);

  useEffect(() => {
    api.getNetwork()
      .then((n) => {
        if (n?.url && /localhost|127\.0\.0\.1/i.test(defaultUrl)) {
          setUrl(n.url);
        }
      })
      .catch(() => {})
      .finally(() => setLoadingIp(false));
  }, [defaultUrl]);

  return (
    <>
      <h3>📱 Conectar desde otro dispositivo</h3>
      <p style={{ fontSize: 13, color: 'var(--muted)' }}>
        Escanea el QR con el teléfono (misma WiFi). La URL se detecta automáticamente desde el backend.
      </p>
      <div style={{ background: '#fff', padding: 16, borderRadius: 12, width: 220, margin: '12px auto', textAlign: 'center' }}>
        <QRCodeSVG value={url || 'http://localhost:8080'} size={180} />
      </div>
      <input className="field" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="http://192.168.1.6:8080" />
      {loadingIp && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>Detectando IP local...</p>}
      {!loadingIp && isLocal && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>No se detectó IP de red; verifica la conexión WiFi o escribe la IP manualmente.</p>}
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 10 }}><button className="btn-xs" onClick={onClose}>Cerrar</button></div>
    </>
  );
}
