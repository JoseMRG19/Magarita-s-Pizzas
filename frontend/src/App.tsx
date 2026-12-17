import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { isMobile as isMobileDevice } from 'react-device-detect';
import EmojiPicker, { Categories } from 'emoji-picker-react';
import { api, clearAuthToken, setAuthToken } from './api';
import type { AuditLog, BordePrices, CartItem, CashDay, Category, DailySummary, Order, Product, User } from './types';
import { DEFAULT_BORDE, DEFAULT_CATS, STATUS_ACTION, STATUS_LABELS, STATUS_NEXT, isPizzaCat } from './constants';
import { cop } from './utils/format';
import { localDateKey } from './utils/date';
import { calcUnit, getBordePrice } from './utils/pricing';
import { decodeItemSize, displayItemSize, encodeItemSize, extrasTotal } from './utils/extras';
import { ConfirmDialog } from './components/ConfirmDialog';
import { ProductCard } from './components/ProductCard';
import { CartLines } from './components/CartLines';
import { CheckoutBox } from './components/CheckoutBox';
import { OrderCard } from './components/OrderCard';
import { TicketModal } from './components/modals/TicketModal';
import { CashModal } from './components/modals/CashModal';
import { BordesModal } from './components/modals/BordesModal';
import { CategoriesModal } from './components/modals/CategoriesModal';
import { PrinterModal } from './components/modals/PrinterModal';
import { HistoryModal } from './components/modals/HistoryModal';
import { AuditModal } from './components/modals/AuditModal';
import { QrModal } from './components/modals/QrModal';
import { ExtraItemModal } from './components/modals/ExtraItemModal';
import { HalfPizzaModal } from './components/modals/HalfPizzaModal';

type Mode = 'pc' | 'mob';
type QFilter = 'all' | 'pending' | 'ready' | 'delivered';

type ModalState =
  | { type: 'none' }
  | { type: 'ticket'; order: Order }
  | { type: 'cash'; tab: 'open' | 'movements' | 'summary' }
  | { type: 'qr' }
  | { type: 'products' }
  | { type: 'categories' }
  | { type: 'bordes' }
  | { type: 'printer' }
  | { type: 'history' }
  | { type: 'audit' }
  | { type: 'extra'; cartKey: string }
  | { type: 'half'; product: Product };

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
  const [cashDay, setCashDay] = useState<CashDay | null>(null);
  const cashPromptedDay = useRef('');
  const [cat, setCat] = useState('Todo');
  const [qFilter, setQFilter] = useState<QFilter>('all');
  const [orderSearch, setOrderSearch] = useState('');
  const [search, setSearch] = useState('');
  const [selSize, setSelSize] = useState<Record<string, number>>({});
  const [selBorde, setSelBorde] = useState<Record<string, boolean>>({});
  const [cart, setCart] = useState<CartItem[]>([]);
  const [editingOrderId, setEditingOrderId] = useState<number | null>(null);
  const [savingOrder, setSavingOrder] = useState(false);
  const [delivery, setDelivery] = useState('Domicilio');
  const [deliveryFee, setDeliveryFee] = useState('');
  const [pay, setPay] = useState('Efectivo');
  const [client, setClient] = useState('');
  const [phone, setPhone] = useState('');
  const [addr, setAddr] = useState('');
  const [mobSheet, setMobSheet] = useState(false);
  const sheetInnerRef = useRef<HTMLDivElement | null>(null);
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

  // Al abrir o editar, la hoja vuelve al inicio para no tener que subir.
  useEffect(() => {
    if (!mobSheet) return;
    if (sheetInnerRef.current) sheetInnerRef.current.scrollTop = 0;
  }, [mobSheet, editingOrderId]);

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
      setCashDay(null);
      cashPromptedDay.current = '';
      setLoginError('La sesión expiró. Inicia sesión nuevamente.');
    };
    window.addEventListener('mp:unauthorized', onUnauthorized);
    return () => window.removeEventListener('mp:unauthorized', onUnauthorized);
  }, []);

  const loadAll = async (opts?: { silent?: boolean }) => {
    const silent = !!opts?.silent;
    if (!silent) setLoading(true);
    try {
      const [p, o, s, c, bp] = await Promise.all([
        api.getProducts(),
        api.getOrders(),
        api.getSummary(),
        api.getCategories().catch(() => []),
        api.getBordePrices().catch(() => DEFAULT_BORDE),
      ]);
      setProducts(Array.isArray(p) ? p : []);
      setOrders(Array.isArray(o) ? o : []);
      setSummary(s ?? null);
      setCategories(Array.isArray(c) ? c : []);
      setBordePrices(bp || DEFAULT_BORDE);
      setError('');
    } catch (e) {
      const msg = e instanceof Error ? e.message : 'Error cargando datos';
      if (!silent) setError(msg);
      else console.warn('Refresh silencioso falló:', msg);
    } finally {
      if (!silent) setLoading(false);
    }
  };

  useEffect(() => {
    if (!user) return;
    loadAll();
    const t = setInterval(() => {
      if (document.hidden) return;
      api.getOrders().then((o) => { if (Array.isArray(o)) setOrders(o); }).catch(() => {});
      api.getSummary().then((s) => { if (s) setSummary(s); }).catch(() => {});
      if (user.role === 'admin') {
        api.getCashDay().then((c) => { if (c) setCashDay(c); }).catch(() => {});
      }
    }, 10000);
    return () => clearInterval(t);
  }, [user]);

  useEffect(() => {
    if (!user || user.role !== 'admin') {
      setCashDay(null);
      return;
    }
    let alive = true;
    api.getCashDay()
      .then((c) => {
        if (!alive) return;
        setCashDay(c);
        if (!c.session && cashPromptedDay.current !== c.date) {
          cashPromptedDay.current = c.date;
          setModal({ type: 'cash', tab: 'open' });
        }
      })
      .catch(() => {});
    return () => { alive = false; };
  }, [user]);

  const refreshCash = async () => {
    if (!user || user.role !== 'admin') return;
    try {
      const c = await api.getCashDay();
      setCashDay(c);
    } catch {
      // El refresco de caja no debe romper la pantalla.
    }
  };

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault();
    setLoginError('');
    setLoginLoading(true);
    try {
      const u = await api.login(loginUser.trim(), loginPass);
      cashPromptedDay.current = '';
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
      cashPromptedDay.current = '';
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
    cashPromptedDay.current = '';
    setUser(null);
    clearAuthToken();
    localStorage.removeItem('mp_user');
    setCart([]);
    setOrders([]);
    setProducts([]);
    setSummary(null);
    setCashDay(null);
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
      return [...prev, { key, productId: p.id, name: p.name, size, borde: b, unit, baseUnit: unit, extras: [], qty: 1 }];
    });
  };

  // Pizza mitad y mitad: se cobra el precio más alto de las dos mitades.
  const addHalfPizza = (first: Product, second: Product, sizeName: string, withBorde: boolean, bordeIncluded: boolean) => {
    const priceFirst = first.sizes.find((s) => s.name === sizeName)?.price ?? 0;
    const priceSecond = second.sizes.find((s) => s.name === sizeName)?.price ?? 0;
    const base = Math.max(priceFirst, priceSecond);
    const sizeIndex = Math.max(0, first.sizes.findIndex((s) => s.name === sizeName));
    // Si una mitad es Súper Especial, el borde ya está incluido: no se cobra aparte.
    const bordePrice = withBorde && !bordeIncluded ? getBordePrice(sizeName, sizeIndex, bordePrices) : 0;
    const unit = base + bordePrice;
    const showBorde = withBorde || bordeIncluded;
    const key = `mix-${first.id}-${second.id}-${sizeName}-${showBorde ? 1 : 0}`;
    const name = `Mitad ${first.name} / ${second.name}`;

    setCart((prev) => {
      const ex = prev.find((c) => c.key === key);
      if (ex) return prev.map((c) => (c.key === key ? { ...c, qty: c.qty + 1 } : c));
      return [...prev, { key, productId: first.id, name, size: sizeName, borde: showBorde, unit, baseUnit: unit, extras: [], qty: 1 }];
    });
    showToast(`🍕 Mitad ${first.name} / ${second.name} agregada`);
    setModal({ type: 'none' });
  };

  const addExtra = (name: string, amount: number): boolean => {
    const clean = name.trim();
    const value = Math.round(Number(amount));
    if (!clean) {
      showToast('⚠️ Escribe el ingrediente adicional.');
      return false;
    }
    if (!Number.isFinite(value) || value <= 0) {
      showToast('⚠️ Ingresa un monto válido para el adicional.');
      return false;
    }
    const key = `extra-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
    setCart((prev) => [
      ...prev,
      { key, productId: 'extra', name: `Extra: ${clean}`, size: 'Adicional', borde: false, unit: value, baseUnit: value, extras: [], qty: 1 },
    ]);
    showToast(`➕ Adicional agregado: ${clean}`);
    return true;
  };

  const addExtraToItem = (cartKey: string, name: string, amount: number, extraQty: number): boolean => {
    const cleanName = name.trim();
    const value = Math.round(Number(amount));
    if (!cleanName) {
      showToast('⚠️ Escribe el ingrediente adicional.');
      return false;
    }
    if (!Number.isFinite(value) || value <= 0) {
      showToast('⚠️ Ingresa un monto válido para el adicional.');
      return false;
    }
    const item = cart.find((c) => c.key === cartKey);
    if (!item) {
      showToast('⚠️ El producto ya no está en el pedido.');
      return false;
    }
    const qty = Math.max(1, Math.min(item.qty, Math.round(Number(extraQty) || 1)));
    setCart((prev) => {
      const idx = prev.findIndex((c) => c.key === cartKey);
      if (idx < 0) return prev;
      const line = prev[idx];
      const hadExtras = (line.extras || []).length > 0;
      const extras = [...(line.extras || []), { name: cleanName, amount: value }];
      if (qty >= line.qty) {
        // Todas las unidades de la línea llevan el adicional.
        return prev.map((c, i) => i === idx
          ? { ...c, key: hadExtras ? c.key : `${c.key}-x`, extras, unit: c.unit + value }
          : c);
      }
      // Solo algunas unidades lo llevan: separamos la línea en dos.
      const rest = { ...line, qty: line.qty - qty };
      const withExtra = {
        ...line,
        key: `${line.key}-x${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        qty,
        extras,
        unit: line.unit + value,
      };
      return [...prev.slice(0, idx), rest, withExtra, ...prev.slice(idx + 1)];
    });
    const scope = qty >= item.qty ? 'todo el producto' : `${qty} de ${item.qty} unidades`;
    showToast(`➕ ${cleanName} agregado a ${scope}`);
    return true;
  };

  const removeExtraFromItem = (cartKey: string, index: number) => {
    const item = cart.find((c) => c.key === cartKey);
    const removed = item?.extras?.[index];
    setCart((prev) => {
      const idx = prev.findIndex((c) => c.key === cartKey);
      if (idx < 0) return prev;
      const line = prev[idx];
      const extras = [...(line.extras || [])];
      const [gone] = extras.splice(index, 1);
      if (!gone) return prev;
      const updated = { ...line, extras, unit: Math.max(0, line.unit - gone.amount) };
      let next = prev.map((c, i) => (i === idx ? updated : c));
      if (!extras.length) {
        // Si la línea quedó sin adicionales, la unimos de nuevo con una línea igual.
        const twinIdx = next.findIndex((c, i) => i !== idx
          && !(c.extras?.length)
          && c.productId === updated.productId
          && c.size === updated.size
          && c.borde === updated.borde
          && c.unit === updated.unit);
        if (twinIdx >= 0) {
          next = next
            .map((c, i) => (i === twinIdx ? { ...c, qty: c.qty + updated.qty } : c))
            .filter((_, i) => i !== idx);
        }
      }
      return next;
    });
    showToast(removed ? `➖ ${removed.name} eliminado` : '➖ Adicional eliminado');
  };

  const updateQty = (key: string, delta: number) => {
    setCart((prev) =>
      prev
        .map((c) => (c.key === key ? { ...c, qty: c.qty + delta } : c))
        .filter((c) => c.qty > 0),
    );
  };

  const clearCart = () => {
    if (savingOrder) return;
    setCart([]);
  };

  const startEditOrder = (order: Order) => {
    if (savingOrder) {
      showToast('⏳ Espera a que termine de guardarse el pedido actual.');
      return;
    }
    setEditingOrderId(order.id);
    setDelivery(order.delivery || 'Domicilio');
    setDeliveryFee(order.delivery_fee ? String(order.delivery_fee) : '');
    setPay(order.pay || 'Efectivo');
    setClient(order.client || '');
    setPhone(order.phone || '');
    setAddr(order.addr || '');
    setCart((order.items || []).map((i) => {
      const { base, extras } = decodeItemSize(i.size);
      const unit = i.qty ? i.total / i.qty : i.total;
      const baseUnit = Math.max(0, Math.round(unit - extrasTotal(extras)));
      return {
        key: `${i.product_id}-${base}-${i.borde ? 'b' : 'n'}-${Math.random()}`,
        productId: i.product_id,
        name: i.name,
        size: base,
        borde: !!i.borde,
        qty: i.qty,
        unit,
        baseUnit,
        extras,
      };
    }));
    // Al editar, abrir directamente el modal con el pedido cargado.
    setMobTab('menu');
    setMobSheet(true);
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
    if (savingOrder) return;
    if (!cart.length) return;
    if (!client.trim()) {
      showToast('⚠️ Escribe el nombre del cliente.');
      return;
    }
    if (delivery === 'Domicilio' && !addr.trim()) {
      showToast('⚠️ Escribe la dirección o barrio del domicilio.');
      return;
    }
    if (delivery === 'Mesa' && !addr.trim()) {
      showToast('⚠️ Escribe el número de mesa o una nota.');
      return;
    }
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
      client: client.trim(),
      phone: phone.trim(),
      addr: addr.trim(),
      pay,
      status: current?.status || 'pending',
      total: grandTotal,
      items: cart.map((c) => ({
        product_id: c.productId,
        name: c.name,
        size: encodeItemSize(c.size, c.extras || []),
        borde: c.borde,
        qty: c.qty,
        total: Math.round(c.unit * c.qty * 100) / 100,
      })),
    };

    setSavingOrder(true);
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
      // Refresca en segundo plano: no bloquea la UI ni borra el carrito si falla.
      void loadAll({ silent: true });
    } catch (e) {
      showToast(`Error: ${e instanceof Error ? e.message : 'no se pudo guardar el pedido'}`);
    } finally {
      setSavingOrder(false);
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

  const openCashSummary = async () => {
    try {
      const c = await api.getCashDay();
      setCashDay(c);
      setModal({ type: 'cash', tab: c.session ? 'summary' : 'open' });
    } catch {
      setModal({ type: 'cash', tab: cashDay?.session ? 'summary' : 'open' });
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
      ...(o.items || []).map((i) => `${i.name} ${displayItemSize(i.size)}`),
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
          <span className={`btn-top role-badge ${user?.role === 'admin' ? 'role-admin' : 'role-mesero'}`}>
            👤 {user?.username} ({user?.role === 'admin' ? 'ADMIN' : 'MESERO'})
          </span>
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setNewUserMsg(''); setShowCreateUser(true); }}>➕ Usuario</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setProductModalMode('create'); setModal({ type: 'products' }); }}>➕ Crear Producto</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => { setProductModalMode('edit'); setModal({ type: 'products' }); }}>✏️ Editar Productos</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'categories' })}>📁 Categorías</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'bordes' })}>🧀 Precios de borde</button>}
          {user?.role === 'admin' && mode === 'pc' && <button className="btn-top" onClick={() => setModal({ type: 'printer' })}>🖨️ Impresora</button>}
          <button className="btn-top" onClick={() => setModal({ type: 'history' })}>🗂️ Historial</button>
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'audit' })}>📜 Auditoría</button>}
          {user?.role === 'admin' && <button className="btn-top" onClick={() => setModal({ type: 'cash', tab: cashDay?.session ? 'movements' : 'open' })}>💰 Caja</button>}
          <button className="btn-top" onClick={() => setModal({ type: 'qr' })}><span className="dot-live"></span> QR Móvil</button>
          {user?.role === 'admin' && <button className="btn-top excel" onClick={openCashSummary}>📊 Cierre Caja</button>}
          <button className="btn-top" onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}>🌓</button>
          <button className="btn-top" onClick={handleLogout}>Salir</button>
        </div>
      </header>

      {error && <div style={{ background: '#7a1b1b', color: '#fff', padding: '7px 14px', fontSize: 12 }}>Error: {error}</div>}

      {user?.role === 'admin' && cashDay && !cashDay.session && (
        <div className="cash-warning">
          <span>⚠️ La caja de hoy no tiene base registrada.</span>
          <button className="btn-xs" onClick={() => setModal({ type: 'cash', tab: 'open' })}>Abrir caja</button>
        </div>
      )}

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
            {!visibleOrders.length && <p style={{ color: 'var(--muted)', fontSize: 12, textAlign: 'center', padding: 16 }}>No hay pedidos.</p>}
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
                    onHalf={() => setModal({ type: 'half', product: p })}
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
          <div className="panel-body panel-body-cart">
            <CartLines cart={cart} onQty={updateQty} onExtra={(key) => setModal({ type: 'extra', cartKey: key })} onRemoveExtra={removeExtraFromItem} />
            <CheckoutBox
              delivery={delivery} pay={pay} client={client} phone={phone} addr={addr} total={grandTotal} disabled={!cartCount || (delivery === 'Domicilio' && deliveryFee.trim() === '')}
              deliveryFee={deliveryFee}
              onDelivery={setDelivery} onPay={setPay} onClient={setClient} onPhone={setPhone} onAddr={setAddr} onDeliveryFee={setDeliveryFee}
              onAddExtra={addExtra}
              onSubmit={() => submitOrder('💻 Caja PC')} submitLabel={editingOrderId ? '✏️ Actualizar pedido' : '💾 Guardar pedido'}
              submitting={savingOrder}
              editingOrderId={editingOrderId} onCancelEdit={cancelEditOrder}
            />
          </div>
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
                      onHalf={() => setModal({ type: 'half', product: p })}
                    />
                  ))}
                </div>
              </div>
              <div className={`phone-sheet ${mobSheet ? 'open' : ''} ${editingOrderId ? 'editing' : ''}`} onClick={(e) => { if (e.target === e.currentTarget) setMobSheet(false); }}>
                <div className="phone-sheet-inner" ref={sheetInnerRef}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <h2 style={{ margin: 0, fontFamily: 'Anton, sans-serif', fontWeight: 400 }}>Confirmar Pedido</h2>
                    <button className="btn-xs" onClick={() => setMobSheet(false)}>✕</button>
                  </div>
                  <div className="phone-cart-list"><CartLines cart={cart} onQty={updateQty} onExtra={(key) => setModal({ type: 'extra', cartKey: key })} onRemoveExtra={removeExtraFromItem} /></div>
                  <CheckoutBox
                    delivery={delivery} pay={pay} client={client} phone={phone} addr={addr} total={grandTotal} disabled={!cartCount || (delivery === 'Domicilio' && deliveryFee.trim() === '')}
                    deliveryFee={deliveryFee}
                    onDelivery={setDelivery} onPay={setPay} onClient={setClient} onPhone={setPhone} onAddr={setAddr} onDeliveryFee={setDeliveryFee}
                    onAddExtra={addExtra}
                    onSubmit={() => submitOrder('📱 Celular')} submitLabel={editingOrderId ? '✏️ Actualizar pedido' : '🚀 Enviar Pedido a Caja'}
                    submitting={savingOrder}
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
              {!visibleOrders.length && <p style={{ color: 'var(--muted)', fontSize: 12, textAlign: 'center', padding: 16 }}>No hay pedidos.</p>}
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
            <span>💰 Saldo caja: <b>{cashDay?.session ? cop(cashDay.balance_total) : '—'}</b></span>
          </div>
          <div style={{ color: 'var(--muted)', fontSize: 12 }}>Base de datos: <b>SQLite (margaritas.db)</b> · 100% Offline</div>
        </footer>
      )}

      {modal.type !== 'none' && (
        <div
          className="modal-veil open"
          onClick={(e) => {
            if (e.target !== e.currentTarget) return;
            if (modal.type === 'cash' && modal.tab === 'open' && !cashDay?.session) return;
            setModal({ type: 'none' });
          }}
        >
          <div className="modal-box">
            {modal.type === 'ticket' && <TicketModal order={modal.order} showBrowser={mode === 'pc'} onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'cash' && (
              <CashModal
                cash={cashDay}
                initialTab={modal.tab}
                onRefresh={refreshCash}
                onSkip={() => setModal({ type: 'none' })}
                onClose={() => setModal({ type: 'none' })}
              />
            )}
            {modal.type === 'qr' && <QrModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'products' && <ProductsModal products={products} categories={categories} mode={productModalMode} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'categories' && <CategoriesModal categories={categories} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'bordes' && <BordesModal prices={bordePrices} onClose={() => setModal({ type: 'none' })} onSaved={loadAll} />}
            {modal.type === 'printer' && <PrinterModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'half' && (
              <HalfPizzaModal
                product={modal.product}
                pizzas={products.filter((p) => isPizzaCat(p.cat))}
                bordePrices={bordePrices}
                onAdd={(second, sizeName, withBorde, bordeIncluded) => addHalfPizza(modal.product, second, sizeName, withBorde, bordeIncluded)}
                onClose={() => setModal({ type: 'none' })}
              />
            )}
            {modal.type === 'history' && <HistoryModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'audit' && <AuditModal onClose={() => setModal({ type: 'none' })} />}
            {modal.type === 'extra' && (() => {
              const target = cart.find((c) => c.key === modal.cartKey);
              if (!target) {
                return (
                  <>
                    <h3>Producto no disponible</h3>
                    <p style={{ fontSize: 13, color: 'var(--muted)' }}>El producto ya no está en el pedido actual.</p>
                    <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
                      <button className="btn-xs" onClick={() => setModal({ type: 'none' })}>Cerrar</button>
                    </div>
                  </>
                );
              }
              return (
                <ExtraItemModal
                  itemName={target.name}
                  itemQty={target.qty}
                  onAdd={(name, amount, qty) => addExtraToItem(modal.cartKey, name, amount, qty)}
                  onClose={() => setModal({ type: 'none' })}
                />
              );
            })()}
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
