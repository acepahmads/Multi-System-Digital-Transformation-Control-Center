<template>
  <header class="h-16 bg-white/90 backdrop-blur border-b border-slate-200/80 px-6 flex items-center justify-between sticky top-0 z-20">
    <!-- Left: Global Quick Search Button -->
    <div class="flex items-center space-x-4">
      <button
        type="button"
        @click="$emit('open-search')"
        class="flex items-center space-x-3 w-64 md:w-80 px-3.5 py-1.5 rounded-xl bg-slate-100/80 hover:bg-slate-100 text-slate-500 hover:text-slate-800 text-xs transition-colors border border-transparent hover:border-slate-200"
      >
        <AppIcon name="search" size="16" className="text-slate-400" />
        <span class="flex-1 text-left">Search systems, tasks, risks...</span>
        <kbd class="hidden sm:inline-block font-mono text-[10px] bg-white text-slate-400 px-1.5 py-0.5 rounded border border-slate-200 shadow-2xs">Ctrl K</kbd>
      </button>

      <!-- Tenant Indicator / Switcher -->
      <div class="hidden xl:flex items-center space-x-2 pl-3 border-l border-slate-200 text-xs">
        <span class="text-slate-400 font-medium">Tenant:</span>
        <select
          v-model="activeTenant"
          @change="changeTenant"
          class="bg-transparent font-semibold text-slate-700 hover:text-blue-600 focus:outline-none cursor-pointer py-1"
        >
          <option value="t-cbi-corp">CBI Group Enterprise</option>
          <option value="t-subsidiary-a">Tech Edu Subsidiary</option>
          <option value="t-client-partner">Smart City Partner</option>
        </select>
      </div>
    </div>

    <!-- Right: Presentation Mode, Role Switcher, Notifications, Profile -->
    <div class="flex items-center space-x-3">
      <!-- Presentation Mode Quick Toggle Button -->
      <router-link
        to="/presentation"
        class="hidden sm:inline-flex items-center px-3 py-1.5 rounded-lg text-xs font-semibold bg-blue-50 text-blue-600 hover:bg-blue-100 hover:text-blue-700 transition-colors border border-blue-200/60 shadow-2xs"
      >
        <AppIcon name="presentation" size="14" className="mr-1.5 text-blue-600" />
        Presentation Mode
      </router-link>

      <!-- Customer View Quick Toggle -->
      <router-link
        to="/customer"
        class="hidden sm:inline-flex items-center px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-100 text-slate-700 hover:bg-slate-200 transition-colors"
      >
        <AppIcon name="customer" size="14" className="mr-1.5 text-slate-500" />
        Customer View
      </router-link>

      <!-- Persona / Role Selector (Crucial for testing different role perspectives) -->
      <div class="relative">
        <div class="flex items-center space-x-1.5 bg-slate-50 border border-slate-200/80 px-2.5 py-1 rounded-lg">
          <span class="text-[11px] text-slate-400 font-medium">Role:</span>
          <select
            v-model="activeRole"
            @change="changeRole"
            class="bg-transparent text-xs font-semibold text-slate-800 focus:outline-none cursor-pointer"
          >
            <option value="Super Admin">Super Admin</option>
            <option value="Portfolio Manager">Portfolio Manager</option>
            <option value="Project Manager">Project Manager</option>
            <option value="Product Manager">Product Manager</option>
            <option value="Developer">Developer</option>
            <option value="QA">QA</option>
            <option value="Customer">Customer</option>
            <option value="Executive">Executive</option>
          </select>
        </div>
      </div>

      <!-- Notifications Dropdown -->
      <div class="relative">
        <button
          type="button"
          @click="showNotifications = !showNotifications"
          class="relative p-2 rounded-lg text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors"
          title="Notifications"
        >
          <AppIcon name="bell" size="18" />
          <span
            v-if="unreadCount > 0"
            class="absolute top-1.5 right-1.5 w-2 h-2 bg-rose-500 rounded-full ring-2 ring-white"
          ></span>
        </button>

        <!-- Notification Panel Popover -->
        <div
          v-if="showNotifications"
          class="absolute right-0 mt-2 w-80 rounded-2xl bg-white border border-slate-200 shadow-xl py-3 z-50 animate-in fade-in slide-in-from-top-2 duration-150"
        >
          <div class="flex items-center justify-between px-4 pb-2 border-b border-slate-100">
            <span class="text-xs font-bold text-slate-900">Notifications</span>
            <span class="text-[10px] font-semibold text-blue-600 bg-blue-50 px-2 py-0.5 rounded-full">
              {{ unreadCount }} Unread
            </span>
          </div>

          <div class="max-h-72 overflow-y-auto divide-y divide-slate-50">
            <div
              v-for="n in notifications"
              :key="n.id"
              class="p-3 hover:bg-slate-50 transition-colors cursor-pointer text-left"
              @click="handleNotificationClick(n)"
            >
              <div class="flex items-center justify-between text-[11px] mb-1">
                <span class="font-semibold text-slate-800">{{ n.title }}</span>
                <span v-if="!n.is_read" class="w-1.5 h-1.5 bg-blue-600 rounded-full"></span>
              </div>
              <p class="text-xs text-slate-500 line-clamp-2 leading-relaxed">{{ n.message }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- User Avatar Profile -->
      <div class="flex items-center space-x-2 pl-2 border-l border-slate-200">
        <img
          src="https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=120&auto=format&fit=crop&q=80"
          alt="Avatar"
          class="w-8 h-8 rounded-full ring-2 ring-slate-100 object-cover"
        />
        <div class="hidden md:block text-left">
          <div class="text-xs font-semibold text-slate-800 leading-tight">Arya Wijaya</div>
          <div class="text-[10px] text-slate-400 font-medium">{{ activeRole }}</div>
        </div>
      </div>
    </div>
  </header>
</template>

<script>
import AppIcon from '../common/AppIcon.vue';
import api from '@/api/client';

export default {
  name: 'AppHeader',
  components: { AppIcon },
  data() {
    return {
      activeRole: localStorage.getItem('activeRole') || 'Super Admin',
      activeTenant: localStorage.getItem('activeTenant') || 't-cbi-corp',
      showNotifications: false,
      notifications: [],
    };
  },
  computed: {
    unreadCount() {
      return this.notifications.filter((n) => !n.is_read).length;
    },
  },
  mounted() {
    this.fetchNotifications();
    document.addEventListener('click', this.handleOutsideClick);
  },
  beforeDestroy() {
    document.removeEventListener('click', this.handleOutsideClick);
  },
  methods: {
    async fetchNotifications() {
      try {
        const res = await api.get('/notifications');
        this.notifications = res.data || [];
      } catch (e) {
        console.error('Failed to load notifications', e);
      }
    },
    changeRole() {
      localStorage.setItem('activeRole', this.activeRole);
      // If switched to Customer, automatically navigate to Customer View
      if (this.activeRole === 'Customer') {
        this.$router.push('/customer');
      } else if (this.activeRole === 'Executive') {
        this.$router.push('/presentation');
      }
      this.$emit('role-changed', this.activeRole);
    },
    changeTenant() {
      localStorage.setItem('activeTenant', this.activeTenant);
      window.location.reload();
    },
    async handleNotificationClick(n) {
      if (!n.is_read) {
        try {
          await api.put(`/notifications/${n.id}/read`);
          n.is_read = true;
        } catch (e) {
          // ignore
        }
      }
      this.showNotifications = false;
      if (n.link && this.$route.path !== n.link) {
        this.$router.push(n.link);
      }
    },
    handleOutsideClick(e) {
      if (this.showNotifications && !this.$el.contains(e.target)) {
        this.showNotifications = false;
      }
    },
  },
};
</script>
