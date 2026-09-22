<template>
  <div id="app" class="flex h-full min-h-screen bg-slate-50 text-slate-800">
    <!-- Collapsible Sidebar (hidden in Presentation Mode) -->
    <AppSidebar
      v-if="!isPresentationMode"
      :isCollapsed="isSidebarCollapsed"
      @toggle-collapse="isSidebarCollapsed = $event"
    />

    <!-- Main Content Container -->
    <div class="flex-1 flex flex-col min-w-0 overflow-x-hidden">
      <!-- Header Bar (hidden in Presentation Mode) -->
      <AppHeader
        v-if="!isPresentationMode"
        @open-search="showSearchModal = true"
        @role-changed="onRoleChanged"
      />

      <!-- Content Area -->
      <main :class="['flex-1', isPresentationMode ? 'p-0' : 'p-6 lg:p-8 max-w-7xl mx-auto w-full']">
        <router-view />
      </main>
    </div>

    <!-- Global Spotlight Search Modal (Ctrl+K) -->
    <GlobalSearchModal
      :isOpen="showSearchModal"
      @close="showSearchModal = false"
    />

    <!-- Realtime Live Toast Alert Popover -->
    <div
      v-if="toast"
      class="fixed bottom-6 right-6 z-50 bg-slate-900 text-white px-4 py-3 rounded-2xl shadow-2xl flex items-center space-x-3 border border-slate-700 animate-in slide-in-from-bottom-5 duration-200"
    >
      <span class="w-2.5 h-2.5 rounded-full bg-blue-500 animate-pulse"></span>
      <div class="text-xs">
        <span class="font-bold text-white block">{{ toast.title }}</span>
        <span class="text-slate-400">{{ toast.message }}</span>
      </div>
      <button @click="toast = null" class="text-slate-400 hover:text-white ml-2 text-sm">&times;</button>
    </div>
  </div>
</template>

<script>
import AppSidebar from './components/layout/AppSidebar.vue';
import AppHeader from './components/layout/AppHeader.vue';
import GlobalSearchModal from './components/common/GlobalSearchModal.vue';

export default {
  name: 'App',
  components: { AppSidebar, AppHeader, GlobalSearchModal },
  data() {
    return {
      isSidebarCollapsed: false,
      showSearchModal: false,
      toast: null,
      ws: null,
    };
  },
  computed: {
    isPresentationMode() {
      return this.$route.path === '/presentation';
    },
  },
  mounted() {
    window.addEventListener('keydown', this.handleGlobalKeyDown);
    this.initWebSocket();
  },
  beforeDestroy() {
    window.removeEventListener('keydown', this.handleGlobalKeyDown);
    if (this.ws) {
      this.ws.close();
    }
  },
  methods: {
    handleGlobalKeyDown(e) {
      // Ctrl+K or Cmd+K to open global spotlight search
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        this.showSearchModal = !this.showSearchModal;
      }
    },
    onRoleChanged(role) {
      this.showToast('Role Switched', `Active view persona set to ${role}`);
    },
    showToast(title, message) {
      this.toast = { title, message };
      setTimeout(() => {
        if (this.toast && this.toast.title === title) {
          this.toast = null;
        }
      }, 4000);
    },
    initWebSocket() {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const host = window.location.host;
      const wsUrl = `${protocol}//${host}/api/v1/ws`;

      try {
        this.ws = new WebSocket(wsUrl);
        this.ws.onmessage = (event) => {
          try {
            const msg = JSON.parse(event.data);
            if (msg.event === 'task_completed') {
              this.showToast('Task Completed', msg.data.title || 'A task was marked as done');
            } else if (msg.event === 'risk_created') {
              this.showToast('Risk Logged', msg.data.title || 'A new risk was registered');
            } else if (msg.event === 'issue_created') {
              this.showToast('Issue Reported', msg.data.title || 'New incident reported');
            }
          } catch (e) {
            // ignore non-json
          }
        };
        this.ws.onerror = () => {
          // graceful fallback if ws is unreachable in local dev preview
        };
      } catch (err) {
        console.warn('WebSocket init fallback', err);
      }
    },
  },
};
</script>
