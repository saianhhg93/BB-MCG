(function () {
  try {
    if (!/[?&]lang=/.test(window.location.search) && !window.localStorage.getItem('mc.lang')) {
      window.localStorage.setItem('mc.lang', 'vi');
    }
  } catch (e) {}
  var loc = window.location;
  var wsProto = loc.protocol === 'https:' ? 'wss://' : 'ws://';
  var origin = loc.origin.replace(/\/+$/, '');
  window.__MC_LOCAL_CONFIG__ = {
    serverName: 'BB MCG ',
    wsBase: wsProto + loc.host,
    siteBase: origin + '/',
    resBase: origin + '/assets/',
    dataBase: origin + '/h5/data/',
    otaBase: '',
    proto: 'amf0',
    disableBuiltSocial: true,
    social: null
  };
})();
