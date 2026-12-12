import type { Locale } from './i18n';

export const clusterText: Record<Locale, {
  title: string;
  addCluster: string;
  editCluster: string;
  createTitle: string;
  editTitle: string;
  empty: string;
  defaultBadge: string;
  setDefault: string;
  edit: string;
  remove: string;
  save: string;
  saving: string;
  cancel: string;
  nameZh: string;
  nameEn: string;
  nameEs: string;
  domain: string;
  domainHint: string;
  invalidDomain: string;
  caddyUser: string;
  caddyPassword: string;
  caddyPasswordKeepHint: string;
  clearPassword: string;
  passwordSet: string;
  passwordUnset: string;
  makeDefault: string;
  derivedUrls: string;
  gameConfigUrl: string;
  connectApiUrl: string;
  updatedAt: string;
  notSet: string;
  confirmDelete: (name: string) => string;
  created: string;
  updated: string;
  deleted: string;
  defaultChanged: string;
  unavailable: string;
  domainTaken: string;
  invalidInput: string;
}> = {
  'zh-CN': {
    title: '集群管理',
    addCluster: '新增集群',
    editCluster: '编辑集群',
    createTitle: '新增集群',
    editTitle: '编辑集群',
    empty: '尚未配置任何集群。请先新增集群并设为默认。',
    defaultBadge: '默认',
    setDefault: '设为默认',
    edit: '编辑',
    remove: '删除',
    save: '保存',
    saving: '保存中…',
    cancel: '取消',
    nameZh: '中文名称',
    nameEn: '英文名称',
    nameEs: '西语名称',
    domain: '域名',
    domainHint: '例如 localhost、game.r2f2.com、us.r2f2.com（不含协议和路径）',
    invalidDomain: '域名格式无效，请填写如 localhost 或 game.r2f2.com。',
    caddyUser: 'Caddy 用户名',
    caddyPassword: 'Caddy 密码',
    caddyPasswordKeepHint: '留空则保持当前密码不变',
    clearPassword: '清除已保存的密码',
    passwordSet: '已设置',
    passwordUnset: '未设置',
    makeDefault: '设为前台默认集群',
    derivedUrls: '自动拼接地址',
    gameConfigUrl: '游戏配置地址',
    connectApiUrl: 'Connect API 地址',
    updatedAt: '更新时间',
    notSet: '未设置',
    confirmDelete: (name) => `确定删除集群“${name}”吗？`,
    created: '集群已创建。',
    updated: '集群已更新。',
    deleted: '集群已删除。',
    defaultChanged: '默认集群已切换。',
    unavailable: '集群配置暂不可用。',
    domainTaken: '该域名已存在对应的集群配置。',
    invalidInput: '请检查集群名称、域名及 Caddy 凭据格式。',
  },
  en: {
    title: 'Clusters',
    addCluster: 'Add cluster',
    editCluster: 'Edit cluster',
    createTitle: 'Add cluster',
    editTitle: 'Edit cluster',
    empty: 'No clusters configured yet. Add one and set it as default.',
    defaultBadge: 'Default',
    setDefault: 'Set as default',
    edit: 'Edit',
    remove: 'Delete',
    save: 'Save',
    saving: 'Saving…',
    cancel: 'Cancel',
    nameZh: 'Chinese name',
    nameEn: 'English name',
    nameEs: 'Spanish name',
    domain: 'Domain',
    domainHint: 'e.g. localhost, game.r2f2.com, us.r2f2.com (host only, no scheme or path)',
    invalidDomain: 'Invalid domain. Enter a host like localhost or game.r2f2.com.',
    caddyUser: 'Caddy user',
    caddyPassword: 'Caddy password',
    caddyPasswordKeepHint: 'Leave blank to keep the current password',
    clearPassword: 'Clear saved password',
    passwordSet: 'Configured',
    passwordUnset: 'Not set',
    makeDefault: 'Use as default cluster',
    derivedUrls: 'Derived URLs',
    gameConfigUrl: 'Game Config URL',
    connectApiUrl: 'Connect API URL',
    updatedAt: 'Updated',
    notSet: 'Not set',
    confirmDelete: (name) => `Delete cluster "${name}"?`,
    created: 'Cluster created.',
    updated: 'Cluster updated.',
    deleted: 'Cluster deleted.',
    defaultChanged: 'Default cluster updated.',
    unavailable: 'Clusters are temporarily unavailable.',
    domainTaken: 'A cluster with this domain already exists.',
    invalidInput: 'Please check the cluster names, domain, and Caddy credentials.',
  },
  es: {
    title: 'Clústeres',
    addCluster: 'Añadir clúster',
    editCluster: 'Editar clúster',
    createTitle: 'Añadir clúster',
    editTitle: 'Editar clúster',
    empty: 'Aún no hay clústeres configurados. Añade uno y márcalo como predeterminado.',
    defaultBadge: 'Predeterminado',
    setDefault: 'Usar por defecto',
    edit: 'Editar',
    remove: 'Eliminar',
    save: 'Guardar',
    saving: 'Guardando…',
    cancel: 'Cancelar',
    nameZh: 'Nombre en chino',
    nameEn: 'Nombre en inglés',
    nameEs: 'Nombre en español',
    domain: 'Dominio',
    domainHint: 'Ej.: localhost, game.r2f2.com, us.r2f2.com (sin protocolo ni ruta)',
    invalidDomain: 'Dominio no válido. Usa un host como localhost o game.r2f2.com.',
    caddyUser: 'Usuario de Caddy',
    caddyPassword: 'Contraseña de Caddy',
    caddyPasswordKeepHint: 'Déjalo vacío para conservar la contraseña actual',
    clearPassword: 'Borrar contraseña guardada',
    passwordSet: 'Configurada',
    passwordUnset: 'Sin configurar',
    makeDefault: 'Usar como clúster predeterminado',
    derivedUrls: 'URLs generadas',
    gameConfigUrl: 'URL de configuración del juego',
    connectApiUrl: 'URL de Connect API',
    updatedAt: 'Actualizado',
    notSet: 'Sin configurar',
    confirmDelete: (name) => `¿Eliminar el clúster "${name}"?`,
    created: 'Clúster creado.',
    updated: 'Clúster actualizado.',
    deleted: 'Clúster eliminado.',
    defaultChanged: 'Clúster predeterminado actualizado.',
    unavailable: 'La configuración de clústeres no está disponible.',
    domainTaken: 'Ya existe un clúster con este dominio.',
    invalidInput: 'Revisa los nombres, el dominio y las credenciales de Caddy.',
  },
};
