import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { isMobile as isMobileDevice } from 'react-device-detect';
import EmojiPicker, { Categories } from 'emoji-picker-react';
import { api, clearAuthToken, setAuthToken } from './api';
import type { AuditLog, BordePrices, CartItem, Category, DailySummary, Order, Product, User } from './types';

const DEFAULT_BORDE: BordePrices = { P: 8000, S: 12000, M: 15000, L: 17000, XL: 20000 };
const DEFAULT_CATS = ['Tradicionales', 'Especiales', 'Súper Especiales', 'Lasañas', 'Calzones', 'Bebidas'];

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
const getBordePrice = (sizeName: string, sizeIndex: number, prices: BordePrices) => {
  const byName = (prices as unknown as Record<string, number>)[sizeName];
  if (typeof byName === 'number' && Number.isFinite(byName)) return byName;
  const order: (keyof BordePrices)[] = ['P', 'S', 'M', 'L', 'XL'];
  return prices[order[sizeIndex] ?? 'P'] ?? 0;
};

const calcUnit = (p: Product, si: number, b: boolean, bordePrices: BordePrices) => {
  const safeIndex = Math.max(0, Math.min(si, p.sizes.length - 1));
  const base = p.sizes[safeIndex]?.price ?? 0;
  const sizeName = p.sizes[safeIndex]?.name || '';
  return base + (b && p.borde ? getBordePrice(sizeName, safeIndex, bordePrices) : 0);
};
const localDateKey = () => {
  const d = new Date();
  // Día operativo: inicia a las 12:00 pm.
  if (d.getHours() < 12) d.setDate(d.getDate() - 1);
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
  | { type: 'categories' }
  | { type: 'bordes' }
  | { type: 'history' }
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
  const [categories, setCategories] = useState<Category[]>([]);
  const [bordePrices, setBordePrices] = useState<BordePrices>(DEFAULT_BORDE);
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
  const [deliveryFee, setDeliveryFee] = useState('');
  const [pay, setPay] = useState('Efectivo');
  const [client, setClient] = useState('');
  const [phone, setPhone] = useState('');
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
  const [productModalMode, setProductModalMode] = useState<'create' | 'edit'>('edit');
  const [toast, setToast] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [confirmDialog, setConfirmDialog] = useState<{ title: string; text: string; confirmLabel: string; danger?: boolean; onConfirm: () => void } | null>(null);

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
      const [p, o, s, c, bp] = await Promise.all([
        api.getProducts(),
        api.getOrders(),
        api.getSummary(),
        api.getCategories().catch(() => []),
        api.getBordePrices().catch(() => DEFAULT_BORDE),
      ]);
      setProducts(p || []);
      setOrders(o || []);
      setSummary(s);
      setCategories(c || []);
      setBordePrices(bp || DEFAULT_BORDE);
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

  const menuCats = useMemo(() => {
    const names = categories.length
      ? categories.map((c) => c.name)
      : Array.from(new Set([...DEFAULT_CATS, ...products.map((p) => p.cat).filter(Boolean)]));
    return ['Todo', ...Array.from(new Set(names.filter(Boolean)))];
  }, [categories, products]);

  const filteredProducts = useMemo(() => {
    const q = search.toLowerCase().trim();
    return (products || [])
      .filter((p) => (cat === 'Todo' || p.cat === cat) && (`${p.name} ${p.desc}`).toLowerCase().includes(q))
      .sort((a, b) => Number(a.active === false) - Number(b.active === false));
  }, [products, cat, search]);

  const cartTotal = cart.reduce((s, c) => s + c.unit * c.qty, 0);
  const cartCount = cart.reduce((s, c) => s + c.qty, 0);
  const deliveryFeeNum = delivery === 'Domicilio' ? Math.max(0, Math.round(Number(deliveryFee) || 0)) : 0;
  const grandTotal = cartTotal + deliveryFeeNum;

  const showToast = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(''), 3000);
  };

  const addToCart = (p: Product) => {
    if (p.active === false) {
      showToast('⚠️ Este producto está desactivado.');
      return;
    }
    if (!p.sizes.length) return;
    const si = Math.max(0, Math.min(selSize[p.id] || 0, p.sizes.length - 1));
    const b = !!selBorde[p.id] && !!p.borde;
    const key = `${p.id}-${si}-${b ? 1 : 0}`;
    const size = p.sizes[si]?.name || '';
    const unit = calcUnit(p, si, b, bordePrices);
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
    setDeliveryFee(order.delivery_fee ? String(order.delivery_fee) : '');
    setPay(order.pay || 'Efectivo');
    setClient(order.client || '');
    setPhone(order.phone || '');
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
    setPhone('');
    setAddr('');
    setDelivery('Domicilio');
    setDeliveryFee('');
    setPay('Efectivo');
  };

  const submitOrder = async (source: string) => {
    if (!cart.length) return;
    if (delivery === 'Domicilio' && (!deliveryFee.trim() || !Number.isFinite(Number(deliveryFee)) || Number(deliveryFee) < 0)) {
      showToast('⚠️ Ingresa el valor del domicilio.');
      return;
    }
    const now = new Date();
    const time = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`;
    const current = editingOrderId ? orders.find((o) => o.id === editingOrderId) : null;
    const payload = {
      user_id: user?.id ?? 1,
      time,
      source,
      delivery,
      delivery_fee: deliveryFeeNum,
      client: client.trim() || 'Cliente Mostrador',
      phone: phone.trim(),
      addr: addr.trim(),
      pay,
      status: current?.status || 'pending',
      total: grandTotal,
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
      setPhone('');
      setAddr('');
      setDeliveryFee('');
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

  const deleteOrder = (order: Order) => {
    if (user?.role !== 'admin') return;
    setConfirmDialog({
      title: 'Eliminar pedido',
      text: `¿Deseas eliminar el pedido #${String(order.id).padStart(4, '0')}? Esta acción no se puede deshacer.`,
      confirmLabel: 'Sí, eliminar',
      danger: true,
      onConfirm: async () => {
        setConfirmDialog(null);
        try {
          await api.deleteOrder(order.id);
          setOrders((prev) => prev.filter((o) => o.id !== order.id));
          api.getSummary().then(setSummary).catch(() => {});
          showToast(`🗑️ Pedido #${String(order.id).padStart(4, '0')} eliminado`);
        } catch (e) {
          showToast(`Error: ${e instanceof Error ? e.message : 'no se pudo eliminar'}`);
        }
      },
    });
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
          <span className="pill-pos">Caja</span>
        </div>

        <div className="top-actions">
          <span className="btn-top">👤 {user?.username} ({user?.role === 'waiter' ? 'mesero' : user?.role})</span>
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setNewUserMsg(''); setShowCreateUser(true); }}>➕ Usuario</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setProductModalMode('create'); setModal({ type: 'products' }); }}>➕ Crear Producto</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setProductModalMode('edit'); setModal({ type: 'products' }); }}>✏️ Editar Productos</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'categories' })}>📁 Categorías</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'bordes' })}>🧀 Precios de borde</button>}
          <button className="btn-top" onClick={() => setModal({ type: 'history' })}>🗂️ Historial</button>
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
              {menuCats.map((c) => (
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
                    bordePrices={bordePrices}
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
            delivery={delivery} pay={pay} client={client} phone={phone} addr={addr} total={grandTotal} disabled={!cartCount || (delivery === 'Domicilio' && deliveryFee.trim() === '')}
            deliveryFee={deliveryFee}
            onDelivery={setDelivery} onPay={setPay} onClient={setClient} onPhone={setPhone} onAddr={setAddr} onDeliveryFee={setDeliveryFee}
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
                  {menuCats.map((c) => (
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
                      bordePrices={bordePrices}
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
                    delivery={delivery} pay={pay} client={client} phone={phone} addr={addr} total={grandTotal} disabled={!cartCount || (delivery === 'Domicilio' && deliveryFee.trim() === '')}
                    deliveryFee={deliveryFee}
                    onDelivery={setDelivery} onPay={setPay} onClient={setClient} onPhone={setPhone} onAddr={setAddr} onDeliveryFee={setDeliveryFee}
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
            {modal.type === 'excel' && <ExcelModal summary={modal.summary} orders={orders || []} onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'qr' && <QrModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'products' && <ProductsModal products={products} categories={categories} mode={productModalMode} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'categories' && <CategoriesModal categories={categories} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'bordes' && <BordesModal prices={bordePrices} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'history' && <HistoryModal onClose={() => setModal({ type: 'none' })} />}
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

      {confirmDialog && (
        <ConfirmDialog
          title={confirmDialog.title}
          text={confirmDialog.text}
          confirmLabel={confirmDialog.confirmLabel}
          danger={confirmDialog.danger}
          onCancel={() => setConfirmDialog(null)}
          onConfirm={() => void confirmDialog.onConfirm()}
        />
      )}

      {toast && <div className="toast" style={{ display: 'block' }}>{toast}</div>}
    </>
  );
}

function ProductCard({ product: p, sizeIdx, borde, bordePrices, onSize, onBorde, onAdd }: {
  product: Product; sizeIdx: number; borde: boolean; bordePrices: BordePrices;
  onSize: (i: number) => void; onBorde: () => void; onAdd: () => void;
}) {
  const [ok, setOk] = useState(false);
  const si = Math.min(sizeIdx, p.sizes.length - 1);
  const b = borde && !!p.borde;
  const price = calcUnit(p, si, b, bordePrices);
  const sizeName = p.sizes[si]?.name || '';
  const bordePrice = getBordePrice(sizeName, si, bordePrices);
  const inactive = p.active === false;
  return (
    <article className={`p-card ${p.cat.includes('Súper') ? 'hot' : ''} ${inactive ? 'inactive' : ''}`}>
      <div className="p-top">
        <div className="p-emoji">{p.emoji}</div>
        <div>
          <h4 className="p-name">{p.name}</h4>
          {p.tag ? <span className="p-tag">{p.tag}</span> : null}
          {inactive && <div><span className="p-badge-off">DESACTIVADO</span></div>}
        </div>
      </div>
      <p className="p-desc">{p.desc}</p>
      <div className="sizes">
        {p.sizes.map((s, idx) => (
          <button key={s.name + idx} className={`sz ${idx === si ? 'active' : ''}`} onClick={() => onSize(idx)} disabled={inactive}>{s.name}</button>
        ))}
      </div>
      {!!p.borde && (
        <button className={`bord-btn ${b ? 'active' : ''}`} onClick={onBorde} disabled={inactive}>
          {b ? '✓ ' : ''}Borde de queso +{cop(bordePrice)}
        </button>
      )}
      <div className="p-buy">
        <span className="p-price">{cop(price)}</span>
        <button className={`btn-add ${ok ? 'ok' : ''}`} disabled={inactive} onClick={() => { if (inactive) return; onAdd(); setOk(true); setTimeout(() => setOk(false), 500); }}>
          {inactive ? 'No disponible' : (ok ? '✓' : 'Agregar')}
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
  delivery: string; pay: string; client: string; phone: string; addr: string; total: number; disabled: boolean;
  deliveryFee: string;
  onDelivery: (v: string) => void; onPay: (v: string) => void; onClient: (v: string) => void; onPhone: (v: string) => void; onAddr: (v: string) => void; onDeliveryFee: (v: string) => void;
  onSubmit: () => void; submitLabel: string;
  editingOrderId?: number | null; onCancelEdit?: () => void;
}) {
  const { delivery, pay, client, phone, addr, total, disabled, deliveryFee, onDelivery, onPay, onClient, onPhone, onAddr, onDeliveryFee, onSubmit, submitLabel, editingOrderId, onCancelEdit } = props;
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
      {delivery === 'Domicilio' && (
        <input className="field" placeholder="Teléfono (para el domicilio)" value={phone} onChange={(e) => onPhone(e.target.value)} inputMode="tel" />
      )}
      <input className="field" placeholder={delivery === 'Mesa' ? 'Nota' : delivery === 'Recoger' ? 'Nota (opcional)' : 'Dirección o barrio'} value={addr} onChange={(e) => onAddr(e.target.value)} />
      {delivery === 'Domicilio' && (
        <div>
          <input
            className="field"
            type="number"
            min={0}
            placeholder="Valor del domicilio (obligatorio)"
            value={deliveryFee}
            onChange={(e) => onDeliveryFee(e.target.value)}
            required
          />
          <div style={{ fontSize: 12, color: 'var(--muted)', marginTop: 4 }}>
            Ingresa el valor del domicilio según distancia/pueblo/hora.
          </div>
        </div>
      )}
      <div className="seg-group">
        {['Efectivo', 'Transferencia', 'Tarjeta'].map((v) => (
          <button key={v} className={`seg-btn pay ${pay === v ? 'active' : ''}`} onClick={() => onPay(v)}>
            {v === 'Efectivo' ? '💵 Efectivo' : v === 'Transferencia' ? '📲 Transf.' : '💳 Tarjeta'}
          </button>
        ))}
      </div>
      {delivery === 'Domicilio' && (
        <div className="total-row" style={{ fontSize: 13, color: 'var(--muted)' }}>
          <span>Domicilio</span>
          <span>{cop(Math.max(0, Math.round(Number(deliveryFee) || 0)))}</span>
        </div>
      )}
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
      {o.phone ? <div className="order-meta">📞 {o.phone}</div> : null}
      {o.delivery === 'Domicilio' && o.delivery_fee ? <div className="order-meta">🛵 Domicilio: {cop(o.delivery_fee)}</div> : null}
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
        ${o.phone ? `<div><b>Tel:</b> ${o.phone}</div>` : ''}
        ${o.addr ? `<div><b>Dir/Nota:</b> ${o.addr}</div>` : ''}
        <div><b>Pago:</b> ${o.pay}</div>
        <hr/>
        ${itemsHtml}
        ${o.delivery === 'Domicilio' && o.delivery_fee ? `<hr/><div class="row"><span>Domicilio</span><span>${cop(o.delivery_fee)}</span></div>` : ''}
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
        {o.phone ? <div><b>Tel:</b> {o.phone}</div> : null}
        {o.addr ? <div><b>Dir/Nota:</b> {o.addr}</div> : null}
        <div><b>Pago:</b> {o.pay}</div>
        <hr />
        {(o.items || []).map((i, idx) => (
          <div key={idx}>
            <div className="row"><span>{i.qty}x {i.name} ({i.size})</span><span>{cop(i.total)}</span></div>
            {i.borde ? <div>  + Borde de queso</div> : null}
          </div>
        ))}
        {o.delivery === 'Domicilio' && o.delivery_fee ? (
          <>
            <hr />
            <div className="row"><span>Domicilio</span><span>{cop(o.delivery_fee)}</span></div>
          </>
        ) : null}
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

function ExcelModal({ summary, orders, onClose }: { summary: DailySummary; orders: Order[]; onClose: () => void }) {
  const sums = summary.by_payment || {};
  const salesTotal = summary.total_sales || 0;
  const deliveryTotal = summary.total_delivery || 0;
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState('');

  const day = summary.date || localDateKey();
  const dayDeliveries = (orders || [])
    .filter((o) => (o.created_at || '').startsWith(day) && o.delivery === 'Domicilio' && (o.delivery_fee || 0) > 0)
    .sort((a, b) => a.id - b.id);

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
        Fecha: <b>{day}</b>
      </p>
      <table className="excel-table">
        <tbody>
          <tr><th>Método de Pago (ventas)</th><th>Total Recaudado</th></tr>
          <tr><td>💵 Efectivo</td><td>{cop(sums['Efectivo'] || 0)}</td></tr>
          <tr><td>📲 Transferencia</td><td>{cop(sums['Transferencia'] || 0)}</td></tr>
          <tr><td>💳 Tarjeta</td><td>{cop(sums['Tarjeta'] || 0)}</td></tr>
          <tr><th>TOTAL VENTAS (sin domicilio) ({summary.total_orders || 0} pedidos)</th><th>{cop(salesTotal)}</th></tr>
        </tbody>
      </table>

      <h4 style={{ margin: '10px 0 6px' }}>🛵 Domicilios del día (separados)</h4>
      {dayDeliveries.length ? (
        <table className="excel-table">
          <tbody>
            <tr><th>Pedido</th><th>Cliente</th><th>Valor domicilio</th></tr>
            {dayDeliveries.map((o) => (
              <tr key={o.id}>
                <td>#{String(o.id).padStart(4, '0')}</td>
                <td>{o.client || '—'}</td>
                <td>{cop(o.delivery_fee || 0)}</td>
              </tr>
            ))}
            <tr><th colSpan={2}>TOTAL DOMICILIOS</th><th>{cop(deliveryTotal)}</th></tr>
          </tbody>
        </table>
      ) : (
        <p style={{ fontSize: 13, color: 'var(--muted)', marginTop: 0 }}>No hubo domicilios cobrados este día.</p>
      )}

      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -2 }}>
        * Los domicilios se muestran aparte y no se suman a la ganancia del día.
      </p>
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

type ProductFormState = {
  id: string;
  cat: string;
  name: string;
  desc: string;
  emoji: string;
  tag: string;
  borde: boolean;
  active: boolean;
  sizes: { name: string; price: string }[];
};

const PIZZA_CATS = ['Tradicionales', 'Especiales', 'Súper Especiales'] as const;
const isPizzaCat = (cat: string) => (PIZZA_CATS as readonly string[]).includes(cat);

const emptyProductForm = (): ProductFormState => ({
  id: '',
  cat: 'Tradicionales',
  name: '',
  desc: '',
  emoji: '🍕',
  tag: '',
  borde: true,
  active: true,
  sizes: [{ name: 'P', price: '' }],
});

function productToForm(p: Product): ProductFormState {
  return {
    id: p.id,
    cat: p.cat || '',
    name: p.name || '',
    desc: p.desc || '',
    emoji: p.emoji || '🍕',
    tag: p.tag || '',
    borde: !!p.borde,
    active: p.active !== false,
    sizes: (p.sizes || []).map((s) => ({ name: s.name, price: String(s.price) })),
  };
}

function ProductsModal({ products, categories, mode, onClose, onSaved }: { products: Product[]; categories: Category[]; mode: 'create' | 'edit'; onClose: () => void; onSaved: () => Promise<void> }) {
  const [selectedId, setSelectedId] = useState(products[0]?.id || '');
  const selected = products.find((p) => p.id === selectedId);
  const [form, setForm] = useState<ProductFormState>(mode === 'create' ? emptyProductForm() : (selected ? productToForm(selected) : emptyProductForm()));
  const [message, setMessage] = useState('');
  const [saving, setSaving] = useState(false);
  const [showEmojiPicker, setShowEmojiPicker] = useState(false);
  const [confirmAction, setConfirmAction] = useState<{ title: string; text: string; confirmLabel: string; onConfirm: () => void } | null>(null);

  useEffect(() => {
    if (mode === 'create') {
      setForm(emptyProductForm());
      setMessage('');
      return;
    }
    if (selected) {
      setForm(productToForm(selected));
      setMessage('');
    }
  }, [mode, selectedId]);

  useEffect(() => {
    if (mode === 'edit' && !selected && products.length) {
      setSelectedId(products[0].id);
    }
  }, [mode, selected, products]);

  const setField = <K extends keyof ProductFormState>(key: K, value: ProductFormState[K]) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  const setSize = (index: number, key: 'name' | 'price', value: string) => {
    setForm((prev) => ({
      ...prev,
      sizes: prev.sizes.map((s, i) => (i === index ? { ...s, [key]: value } : s)),
    }));
  };

  const addSize = () => setForm((prev) => ({ ...prev, sizes: [...prev.sizes, { name: '', price: '' }] }));
  const removeSize = (index: number) => setForm((prev) => ({ ...prev, sizes: prev.sizes.filter((_, i) => i !== index) }));

  const slugify = (value: string) =>
    value
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '')
      .slice(0, 40);

  const buildPayload = (): Product | null => {
    const name = form.name.trim();
    const cat = form.cat.trim();
    const generatedId = `${slugify(name) || 'producto'}-${Date.now().toString().slice(-5)}`;
    const id = mode === 'create' ? generatedId : form.id.trim();
    if (!name) { setMessage('El nombre es requerido.'); return null; }
    if (!name) { setMessage('El nombre es requerido.'); return null; }
    if (!cat) { setMessage('La categoría es requerida.'); return null; }
    if (!form.sizes.length) { setMessage('Agrega al menos un tamaño/precio.'); return null; }

    const sizes: Product['sizes'] = [];
    for (const s of form.sizes) {
      const sizeName = s.name.trim();
      const price = Number(s.price);
      if (!sizeName) { setMessage('Cada tamaño debe tener nombre.'); return null; }
      if (s.price.trim() === '' || !Number.isFinite(price) || price < 0) {
        setMessage(`Precio inválido para el tamaño "${sizeName}".`);
        return null;
      }
      sizes.push({ name: sizeName, price: Math.round(price) });
    }

    return {
      id: mode === 'create' ? id : (selected?.id || id),
      cat,
      name,
      desc: form.desc.trim(),
      emoji: form.emoji.trim() || '🍕',
      tag: form.tag.trim(),
      borde: (form.borde && isPizzaCat(cat)) ? 1 : 0,
      active: form.active,
      sizes,
    };
  };

  const runSave = async (payload: Product) => {
    setSaving(true);
    try {
      if (mode === 'create') {
        const created = await api.createProduct(payload);
        await onSaved();
        setSelectedId(created.id);
        setForm(emptyProductForm());
        setMessage(`✅ Producto "${created.name}" creado`);
      } else {
        const updated = await api.updateProduct(payload);
        await onSaved();
        setSelectedId(updated.id);
        setForm(productToForm(updated));
        setMessage('✅ Producto actualizado');
      }
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo guardar');
    } finally {
      setSaving(false);
    }
  };

  const save = () => {
    setMessage('');
    const payload = buildPayload();
    if (!payload) return;
    setConfirmAction({
      title: mode === 'create' ? 'Confirmar creación' : 'Confirmar edición',
      text: mode === 'create'
        ? `¿Deseas crear el producto "${payload.name}" en la categoría "${payload.cat}"?`
        : `¿Deseas guardar los cambios del producto "${payload.name}"?`,
      confirmLabel: mode === 'create' ? 'Sí, crear' : 'Sí, guardar',
      onConfirm: () => { setConfirmAction(null); void runSave(payload); },
    });
  };

  const deactivate = () => {
    if (!selected) return;
    setConfirmAction({
      title: 'Confirmar desactivación',
      text: `¿Deseas desactivar "${selected.name}"? Ya no aparecerá para venta en el POS.`,
      confirmLabel: 'Sí, desactivar',
      onConfirm: () => {
        setConfirmAction(null);
        void (async () => {
          setSaving(true);
          setMessage('');
          try {
            await api.deactivateProduct(selected.id);
            await onSaved();
            setMessage('✅ Producto desactivado');
            setForm((prev) => ({ ...prev, active: false }));
          } catch (e) {
            setMessage(e instanceof Error ? e.message : 'No se pudo desactivar');
          } finally {
            setSaving(false);
          }
        })();
      },
    });
  };

  const cats = Array.from(new Set([
    ...categories.map((c) => c.name).filter(Boolean),
    ...products.map((p) => p.cat).filter(Boolean),
    'Tradicionales', 'Especiales', 'Súper Especiales', 'Lasañas', 'Calzones', 'Bebidas',
  ]));

  if (mode === 'edit' && !products.length) {
    return (
      <>
        <h3>🍕 Editar producto</h3>
        <p style={{ color: 'var(--muted)' }}>No hay productos cargados para editar.</p>
        <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <button className="btn-xs" onClick={onClose}>Cerrar</button>
        </div>
      </>
    );
  }

  return (
    <>
      <h3>{mode === 'create' ? '➕ Crear producto' : '🍕 Editar producto'}</h3>
      <div className="login-form">
        {mode === 'edit' && (
          <div>
            <label>Producto</label>
            <select className="field" value={selectedId} onChange={(e) => setSelectedId(e.target.value)} style={selected?.active === false ? { borderColor: '#b85c5c', background: '#3a2a2a', color: '#f2c7c7' } : undefined}>
              {products.map((p) => (
                <option key={p.id} value={p.id}>{p.active === false ? '⛔ [DESACTIVADO] ' : '✅ '}{p.cat} · {p.name}</option>
              ))}
            </select>
            {selected && (
              <div style={{ marginTop: 6, fontSize: 12, fontWeight: 700, color: selected.active === false ? '#f2a6a6' : '#8fd19a' }}>
                {selected.active === false ? '● Producto desactivado (no se muestra para venta)' : '● Producto activo (visible en POS)'}
              </div>
            )}
          </div>
        )}

        <div>
          <label>Categoría</label>
          <select className="field" value={form.cat} onChange={(e) => {
            const nextCat = e.target.value;
            setForm((prev) => ({ ...prev, cat: nextCat, borde: isPizzaCat(nextCat) ? prev.borde : false }));
          }}>
            {cats.map((c) => <option key={c} value={c}>{c}</option>)}
          </select>
        </div>
        <div>
          <label>Nombre</label>
          <input className="field" value={form.name} onChange={(e) => setField('name', e.target.value)} />
        </div>
        <div>
          <label>Descripción</label>
          <input className="field" value={form.desc} onChange={(e) => setField('desc', e.target.value)} />
        </div>
        <div>
          <label>Emoji</label>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginTop: 6, flexWrap: 'wrap' }}>
            <div style={{ fontSize: 28, lineHeight: 1, minWidth: 40, textAlign: 'center' }}>{form.emoji || '🍕'}</div>
            <button type="button" className="btn-xs" onClick={() => setShowEmojiPicker((v) => !v)}>
              {showEmojiPicker ? 'Cerrar emojis' : 'Elegir emoji'}
            </button>
          </div>
          {showEmojiPicker && (
            <div style={{ marginTop: 8, maxWidth: '100%', overflow: 'auto' }}>
              <EmojiPicker
                onEmojiClick={(emojiData) => { setField('emoji', emojiData.emoji); setShowEmojiPicker(false); }}
                width="100%"
                height={320}
                searchPlaceholder="Buscar emoji..."
                previewConfig={{ showPreview: false }}
                categories={[
                  { category: Categories.FOOD_DRINK, name: 'Comida y bebida' },
                ]}
              />
            </div>
          )}
        </div>
        <div>
          <label>Tag</label>
          <input className="field" value={form.tag} onChange={(e) => setField('tag', e.target.value)} placeholder="ej: Especial" />
        </div>

        <div>
          <label>Tamaños / precios</label>
          <div className="product-prices">
            {form.sizes.map((size, index) => (
              <div key={index} style={{ display: 'grid', gap: 6 }}>
                <input className="field" placeholder="Tamaño (ej: M)" value={size.name} onChange={(e) => setSize(index, 'name', e.target.value)} />
                <input className="field" type="number" min={0} placeholder="Precio" value={size.price} onChange={(e) => setSize(index, 'price', e.target.value)} />
                {form.sizes.length > 1 && <button className="btn-xs" type="button" onClick={() => removeSize(index)}>Quitar</button>}
              </div>
            ))}
          </div>
          <button className="btn-xs" type="button" style={{ marginTop: 8 }} onClick={addSize}>+ Tamaño</button>
        </div>

        {isPizzaCat(form.cat) ? (
          <label style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <input type="checkbox" checked={form.borde} onChange={(e) => setField('borde', e.target.checked)} />
            Permite borde de queso
          </label>
        ) : (
          <div style={{ fontSize: 12, color: 'var(--muted)' }}>
            El borde de queso solo aplica para pizzas (Tradicionales, Especiales, Súper Especiales).
          </div>
        )}
        <label style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <input type="checkbox" checked={form.active} onChange={(e) => setField('active', e.target.checked)} />
          Producto activo (visible en POS)
        </label>

        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}
      </div>
      <div style={{ display: 'flex', gap: 8, justifyContent: 'space-between', flexWrap: 'wrap' }}>
        <div>
          {mode === 'edit' && selected && selected.active !== false && (
            <button className="btn-xs" onClick={deactivate} disabled={saving} style={{ background: '#7a2a1b' }}>Desactivar</button>
          )}
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn-xs" onClick={onClose}>Cerrar</button>
          <button className="btn-xs ok" onClick={save} disabled={saving || !form.name.trim()}>
            {saving ? 'Guardando...' : (mode === 'create' ? '➕ Crear producto' : '💾 Guardar cambios')}
          </button>
        </div>
      </div>

      {confirmAction && (
        <ConfirmDialog
          title={confirmAction.title}
          text={confirmAction.text}
          confirmLabel={confirmAction.confirmLabel}
          danger={confirmAction.confirmLabel.toLowerCase().includes('desactivar')}
          onCancel={() => setConfirmAction(null)}
          onConfirm={confirmAction.onConfirm}
          busy={saving}
        />
      )}
    </>
  );
}

function BordesModal({ prices, onClose, onSaved }: { prices: BordePrices; onClose: () => void; onSaved: () => Promise<void> }) {
  const [form, setForm] = useState<BordePrices>(prices);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');
  const [confirmSave, setConfirmSave] = useState(false);

  useEffect(() => { setForm(prices); }, [prices]);

  const setVal = (key: keyof BordePrices, value: string) => {
    const n = Number(value);
    setForm((prev) => ({ ...prev, [key]: Number.isFinite(n) && n >= 0 ? Math.round(n) : 0 }));
  };

  const save = async () => {
    setSaving(true);
    setMessage('');
    try {
      await api.setBordePrices(form);
      setMessage('✅ Precios de borde actualizados');
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo guardar');
    } finally {
      setSaving(false);
      setConfirmSave(false);
    }
  };

  return (
    <>
      <h3>🧀 Precios de borde</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Estos precios se usan solo cuando una pizza tiene activada la opción de borde.
      </p>
      <div className="login-form">
        {(['P', 'S', 'M', 'L', 'XL'] as (keyof BordePrices)[]).map((k) => (
          <div key={k}>
            <label>Tamaño {k}</label>
            <input className="field" type="number" min={0} value={form[k]} onChange={(e) => setVal(k, e.target.value)} />
          </div>
        ))}
        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}
      </div>
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
        <button className="btn-xs ok" onClick={() => setConfirmSave(true)} disabled={saving}>{saving ? 'Guardando...' : '💾 Guardar'}</button>
      </div>
      {confirmSave && (
        <ConfirmDialog
          title="Guardar precios de borde"
          text="¿Deseas actualizar los precios del borde de queso?"
          confirmLabel="Sí, guardar"
          onCancel={() => setConfirmSave(false)}
          onConfirm={() => void save()}
          busy={saving}
        />
      )}
    </>
  );
}

function CategoriesModal({ categories, onClose, onSaved }: { categories: Category[]; onClose: () => void; onSaved: () => Promise<void> }) {
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');
  const [confirmCreate, setConfirmCreate] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState<Category | null>(null);

  const runCreate = async (trimmed: string) => {
    setSaving(true);
    setMessage('');
    try {
      await api.createCategory(trimmed);
      setName('');
      setMessage(`✅ Categoría "${trimmed}" creada`);
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo crear la categoría');
    } finally {
      setSaving(false);
    }
  };

  const runDelete = async (category: Category) => {
    setSaving(true);
    setMessage('');
    try {
      await api.deleteCategory(category.id);
      setMessage(`✅ Categoría "${category.name}" eliminada`);
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo eliminar la categoría');
    } finally {
      setSaving(false);
    }
  };

  const create = () => {
    const trimmed = name.trim();
    if (!trimmed) { setMessage('Escribe el nombre de la categoría.'); return; }
    setConfirmCreate(trimmed);
  };

  return (
    <>
      <h3>📁 Categorías</h3>
      <div className="login-form">
        <div>
          <label>Nueva categoría</label>
          <input className="field" value={name} onChange={(e) => setName(e.target.value)} placeholder="Ej: Hamburguesas" maxLength={40} />
        </div>
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <button className="btn-xs ok" onClick={create} disabled={saving || !name.trim()}>
            {saving ? 'Guardando...' : '➕ Crear categoría'}
          </button>
        </div>
        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}

        <div>
          <label>Categorías existentes</label>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginTop: 6 }}>
            {categories.length ? categories.map((c) => (
              <span key={c.id} className="status-pill status-ready" style={{ fontSize: 12, display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                {c.name}
                <button
                  type="button"
                  onClick={() => setConfirmDelete(c)}
                  disabled={saving}
                  title={`Eliminar ${c.name}`}
                  style={{ border: 0, background: 'transparent', color: '#ff9b9b', cursor: 'pointer', fontWeight: 700 }}
                >
                  ✕
                </button>
              </span>
            )) : <span style={{ color: 'var(--muted)', fontSize: 13 }}>No hay categorías.</span>}
          </div>
          <div style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>
            Solo se pueden eliminar categorías que no tengan productos.
          </div>
        </div>
      </div>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>

      {confirmCreate && (
        <ConfirmDialog
          title="Confirmar creación"
          text={`¿Deseas crear la categoría "${confirmCreate}"?`}
          confirmLabel="Sí, crear"
          onCancel={() => setConfirmCreate(null)}
          onConfirm={() => { const v = confirmCreate; setConfirmCreate(null); void runCreate(v); }}
          busy={saving}
        />
      )}

      {confirmDelete && (
        <ConfirmDialog
          title="Eliminar categoría"
          text={`¿Deseas eliminar la categoría "${confirmDelete.name}"?`}
          confirmLabel="Sí, eliminar"
          danger
          onCancel={() => setConfirmDelete(null)}
          onConfirm={() => { const c = confirmDelete; setConfirmDelete(null); void runDelete(c); }}
          busy={saving}
        />
      )}
    </>
  );
}

function ConfirmDialog({ title, text, confirmLabel, danger, onCancel, onConfirm, busy }: { title: string; text: string; confirmLabel: string; danger?: boolean; onCancel: () => void; onConfirm: () => void; busy?: boolean }) {
  return (
    <div className="confirm-overlay" role="dialog" aria-modal="true">
      <div className="confirm-box">
        <h4>{title}</h4>
        <p>{text}</p>
        <div className="confirm-actions">
          <button className="btn-xs" onClick={onCancel} disabled={busy}>Cancelar</button>
          <button className="btn-xs ok" style={danger ? { background: '#7a1b1b', borderColor: '#a33' } : undefined} onClick={onConfirm} disabled={busy}>{confirmLabel}</button>
        </div>
      </div>
    </div>
  );
}

function HistoryModal({ onClose }: { onClose: () => void }) {
  const [date, setDate] = useState(localDateKey());
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<Order | null>(null);

  const load = async (d: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await api.getOrders(d);
      setOrders(data || []);
      setSelected(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo cargar el historial');
      setOrders([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { void load(date); }, [date]);

  const salesTotal = orders.reduce((sum, o) => sum + (o.total - (o.delivery_fee || 0)), 0);
  const deliveryTotal = orders.reduce((sum, o) => sum + (o.delivery_fee || 0), 0);

  return (
    <>
      <h3>🗂️ Historial de pedidos</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Día operativo (corte 12:00 p. m.). Selecciona una fecha para ver los pedidos.
      </p>
      <div className="login-form">
        <div>
          <label>Fecha</label>
          <input className="field" type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        </div>
      </div>

      {loading && <p style={{ color: 'var(--muted)' }}>Cargando...</p>}
      {error && <div className="login-error">{error}</div>}

      {!loading && !error && (
        <>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', margin: '10px 0' }}>
            <span className="status-pill status-ready">Pedidos: {orders.length}</span>
            <span className="status-pill status-pending">Ventas: {cop(salesTotal)}</span>
            <span className="status-pill status-delivered">Domicilios: {cop(deliveryTotal)}</span>
          </div>

          <div className="audit-scroll" style={{ maxHeight: 260 }}>
            <table className="excel-table">
              <tbody>
                <tr><th>#</th><th>Hora</th><th>Cliente</th><th>Entrega</th><th>Total</th><th>Estado</th></tr>
                {orders.map((o) => (
                  <tr key={o.id} onClick={() => setSelected(o)} style={{ cursor: 'pointer', background: selected?.id === o.id ? 'rgba(226,169,59,.12)' : undefined }}>
                    <td>#{String(o.id).padStart(4, '0')}</td>
                    <td>{o.time}</td>
                    <td>{o.client}</td>
                    <td>{o.delivery}</td>
                    <td>{cop(o.total)}</td>
                    <td>{STATUS_LABELS[o.status] || o.status}</td>
                  </tr>
                ))}
                {!orders.length && <tr><td colSpan={6} style={{ color: 'var(--muted)' }}>No hay pedidos para esta fecha.</td></tr>}
              </tbody>
            </table>
          </div>

          {selected && (
            <div style={{ marginTop: 12, border: '1px solid var(--line)', borderRadius: 10, padding: 12, background: 'var(--surface-2)' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                <b>Pedido #{String(selected.id).padStart(4, '0')}</b>
                <span>{STATUS_LABELS[selected.status] || selected.status}</span>
              </div>
              <div style={{ fontSize: 13, color: 'var(--muted)', marginTop: 6 }}>
                {selected.delivery} · {selected.client} {selected.addr ? `(${selected.addr})` : ''} · {selected.pay}
              </div>
              {selected.phone ? <div style={{ fontSize: 13, color: 'var(--muted)', marginTop: 4 }}>📞 {selected.phone}</div> : null}
              <div style={{ marginTop: 8 }}>
                {(selected.items || []).map((i, idx) => (
                  <div key={idx} style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: 13, padding: '2px 0' }}>
                    <span>{i.qty}x {i.name} ({i.size}){i.borde ? ' +borde' : ''}</span>
                    <span>{cop(i.total)}</span>
                  </div>
                ))}
              </div>
              {selected.delivery === 'Domicilio' && (selected.delivery_fee || 0) > 0 && (
                <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: 13, marginTop: 6 }}>
                  <span>🛵 Domicilio</span><span>{cop(selected.delivery_fee || 0)}</span>
                </div>
              )}
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontWeight: 700, marginTop: 8 }}>
                <span>Total</span><span>{cop(selected.total)}</span>
              </div>
            </div>
          )}
        </>
      )}

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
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
        Escanea el código QR con el teléfono conectado a la misma red WiFi.
      </p>
      <div style={{ background: '#fff', padding: 16, borderRadius: 12, width: 220, margin: '12px auto', textAlign: 'center' }}>
        <QRCodeSVG value={url || window.location.origin} size={180} />
      </div>
      <input className="field" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="Dirección de conexión" />
      {loadingIp && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>Cargando enlace de conexión...</p>}
      {!loadingIp && isLocal && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>Si no conecta, verifica la WiFi o escribe la dirección manualmente.</p>}
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 10 }}><button className="btn-xs" onClick={onClose}>Cerrar</button></div>
    </>
  );
}
