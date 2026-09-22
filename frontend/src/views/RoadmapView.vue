<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Visual Product Roadmap 2026</h2>
        <p class="text-xs text-slate-500 mt-0.5">Quarterly delivery timeline, phase progression, and architectural milestones per system</p>
      </div>
      <div class="flex items-center space-x-2">
        <button
          type="button"
          @click="showDeleteAllModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer"
        >
          <AppIcon name="trash" size="14" className="mr-1.5" />
          Delete All
        </button>
        <button
          type="button"
          @click="openCreateModal"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
        >
          <AppIcon name="plus" size="14" className="mr-1.5" />
          Add Deliverable
        </button>
        <router-link
          to="/presentation"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-white border border-slate-200/80 text-slate-700 hover:bg-slate-50 shadow-sm transition-colors"
        >
          <AppIcon name="presentation" size="14" className="mr-1.5" />
          Present Roadmap
        </router-link>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card flex items-center justify-between">
      <div class="flex items-center space-x-3 text-xs">
        <span class="font-semibold text-slate-500">Filter System:</span>
        <select
          v-model="selectedSystem"
          @change="fetchRoadmaps"
          class="bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 font-medium focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="all">All Systems ({{ systems.length }})</option>
          <option v-for="sys in systems" :key="sys.id" :value="sys.id">
            {{ sys.code }} - {{ sys.name }}
          </option>
        </select>
      </div>

      <!-- Legend -->
      <div class="hidden sm:flex items-center space-x-4 text-[11px] text-slate-500">
        <span class="flex items-center"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500 mr-1.5"></span> Completed</span>
        <span class="flex items-center"><span class="w-2.5 h-2.5 rounded-full bg-blue-600 mr-1.5"></span> In Progress</span>
        <span class="flex items-center"><span class="w-2.5 h-2.5 rounded-full bg-slate-300 mr-1.5"></span> Planned</span>
      </div>
    </div>

    <!-- Visual Quarterly Gantt Chart (Section 13) -->
    <div class="bg-white border border-slate-200/80 rounded-2xl shadow-card overflow-hidden">
      <!-- Timeline Header -->
      <div class="grid grid-cols-12 border-b border-slate-200 bg-slate-50 text-center text-xs font-bold text-slate-700 py-3">
        <div class="col-span-4 text-left pl-6">Phase & System Scope</div>
        <div class="col-span-2 border-l border-slate-200">Q1 2026 <span class="text-[10px] text-slate-400 block font-normal">Jan - Mar</span></div>
        <div class="col-span-2 border-l border-slate-200">Q2 2026 <span class="text-[10px] text-slate-400 block font-normal">Apr - Jun</span></div>
        <div class="col-span-2 border-l border-slate-200 bg-blue-50/50 text-blue-900">Q3 2026 <span class="text-[10px] text-blue-500 block font-bold">Current (Jul - Sep)</span></div>
        <div class="col-span-2 border-l border-slate-200">Q4 2026 <span class="text-[10px] text-slate-400 block font-normal">Oct - Dec</span></div>
      </div>

      <!-- Empty State -->
      <div v-if="roadmaps.length === 0" class="py-16 text-center text-slate-400 text-xs">
        No roadmap items found for this system filter. Click "Add Deliverable" to create a roadmap milestone.
      </div>

      <!-- Roadmap Rows -->
      <div v-else class="divide-y divide-slate-100">
        <div
          v-for="item in roadmaps"
          :key="item.id"
          class="grid grid-cols-12 items-center py-3.5 hover:bg-slate-50/70 transition-colors group"
        >
          <!-- Left: Name, System, Phase and Quick Actions -->
          <div class="col-span-4 pl-6 pr-4 flex items-center justify-between">
            <div class="min-w-0 flex-1 pr-2">
              <span class="text-[10px] font-bold text-blue-600 uppercase tracking-wider block truncate">
                {{ item.system_name || 'System' }}
              </span>
              <h4 class="text-xs font-bold text-slate-900 leading-snug truncate" :title="item.name">{{ item.name }}</h4>
              <div class="flex items-center space-x-2 mt-1">
                <span class="text-[10px] text-slate-400">Phase: {{ item.phase }}</span>
                <span class="text-[10px] font-semibold text-slate-700">● {{ Math.round(item.progress) }}%</span>
                <span :class="['text-[9px] px-1.5 py-0.2 rounded font-semibold', getStatusBadge(item.status)]">
                  {{ item.status }}
                </span>
              </div>
            </div>

            <!-- Action buttons: Edit & Delete -->
            <div class="flex items-center space-x-1 shrink-0 opacity-80 group-hover:opacity-100 transition-opacity">
              <button
                type="button"
                class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 transition-colors cursor-pointer"
                title="Edit Roadmap Item"
                @click="openEditModal(item)"
              >
                <AppIcon name="edit" size="14" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                title="Delete Roadmap Item"
                @click="openDeleteModal(item)"
              >
                <AppIcon name="trash" size="14" />
              </button>
            </div>
          </div>

          <!-- Right 8 Cols: Gantt Bar across 12 months -->
          <div class="col-span-8 px-4 relative h-8 flex items-center">
            <!-- Background Quarter Grid Lines -->
            <div class="absolute inset-0 grid grid-cols-4 pointer-events-none">
              <div class="border-l border-slate-100"></div>
              <div class="border-l border-slate-100"></div>
              <div class="border-l border-blue-100 bg-blue-50/20"></div>
              <div class="border-l border-slate-100"></div>
            </div>

            <!-- The Interactive Timeline Bar -->
            <div
              :class="['relative h-5 rounded-lg shadow-xs flex items-center px-2 text-[10px] font-bold text-white transition-all duration-300 cursor-pointer hover:brightness-110', getBarClass(item)]"
              :style="getBarStyle(item)"
              :title="`${item.name} (${item.quarter} | Month ${item.start_month}-${item.end_month} | ${item.progress}%)`"
              @click="openEditModal(item)"
            >
              <span class="truncate">{{ item.name }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 1. CREATE ROADMAP ITEM MODAL -->
    <Modal
      :isOpen="showCreateModal"
      title="Add Roadmap Deliverable"
      subtitle="Define a visual roadmap milestone or phase across the quarterly schedule"
      maxWidth="md"
      @close="showCreateModal = false"
    >
      <form @submit.prevent="createRoadmap" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System *</label>
          <select
            v-model="newItem.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.code }} - {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Deliverable / Phase Name *</label>
          <input
            v-model="newItem.name"
            type="text"
            required
            placeholder="e.g. Phase 2 - Smart Attendance Core API"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Phase Classification</label>
            <select
              v-model="newItem.phase"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="p in phaseOptions" :key="p" :value="p">{{ p }}</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Primary Quarter</label>
            <select
              v-model="newItem.quarter"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Q1 2026">Q1 2026</option>
              <option value="Q2 2026">Q2 2026</option>
              <option value="Q3 2026">Q3 2026</option>
              <option value="Q4 2026">Q4 2026</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Start Month</label>
            <select
              v-model.number="newItem.start_month"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="m in monthOptions" :key="m.value" :value="m.value">
                {{ m.label }}
              </option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">End Month</label>
            <select
              v-model.number="newItem.end_month"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="m in monthOptions" :key="m.value" :value="m.value">
                {{ m.label }}
              </option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Status</label>
            <select
              v-model="newItem.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Planned">Planned</option>
              <option value="In Progress">In Progress</option>
              <option value="Completed">Completed</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Progress ({{ newItem.progress }}%)</label>
            <input
              v-model.number="newItem.progress"
              type="number"
              min="0"
              max="100"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showCreateModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
          >
            Create Deliverable
          </button>
        </div>
      </form>
    </Modal>

    <!-- 2. EDIT ROADMAP ITEM MODAL -->
    <Modal
      :isOpen="showEditModal"
      title="Edit Roadmap Deliverable"
      :subtitle="editItem ? `Modifying ${editItem.name}` : ''"
      maxWidth="md"
      @close="showEditModal = false"
    >
      <form v-if="editItem" @submit.prevent="updateRoadmap" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System *</label>
          <select
            v-model="editItem.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.code }} - {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Deliverable / Phase Name *</label>
          <input
            v-model="editItem.name"
            type="text"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Phase Classification</label>
            <select
              v-model="editItem.phase"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="p in phaseOptions" :key="p" :value="p">{{ p }}</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Primary Quarter</label>
            <select
              v-model="editItem.quarter"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Q1 2026">Q1 2026</option>
              <option value="Q2 2026">Q2 2026</option>
              <option value="Q3 2026">Q3 2026</option>
              <option value="Q4 2026">Q4 2026</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Start Month</label>
            <select
              v-model.number="editItem.start_month"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="m in monthOptions" :key="m.value" :value="m.value">
                {{ m.label }}
              </option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">End Month</label>
            <select
              v-model.number="editItem.end_month"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option v-for="m in monthOptions" :key="m.value" :value="m.value">
                {{ m.label }}
              </option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Status</label>
            <select
              v-model="editItem.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Planned">Planned</option>
              <option value="In Progress">In Progress</option>
              <option value="Completed">Completed</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Progress ({{ Math.round(editItem.progress || 0) }}%)</label>
            <div class="flex items-center space-x-2">
              <input
                v-model.number="editItem.progress"
                type="range"
                min="0"
                max="100"
                step="5"
                class="w-full accent-blue-600 cursor-pointer"
              />
              <input
                v-model.number="editItem.progress"
                type="number"
                min="0"
                max="100"
                class="w-16 bg-slate-50 border border-slate-200 rounded-lg px-2 py-1 text-center text-xs font-bold"
              />
            </div>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showEditModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
          >
            Update Deliverable
          </button>
        </div>
      </form>
    </Modal>

    <!-- 3. DELETE ROADMAP ITEM CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteModal"
      title="Delete Roadmap Deliverable"
      maxWidth="md"
      @close="showDeleteModal = false"
    >
      <div v-if="deleteItem" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Delete roadmap deliverable?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Are you sure you want to delete <strong class="font-bold">{{ deleteItem.name }}</strong>?
              This will remove it from the visual timeline and quarterly projections.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Quarter:</span>
            <span class="font-semibold text-slate-800">{{ deleteItem.quarter }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Phase:</span>
            <span class="font-semibold text-slate-800">{{ deleteItem.phase }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">System:</span>
            <span class="font-semibold text-slate-800">{{ deleteItem.system_name || deleteItem.system_id }}</span>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="button"
            @click="confirmDelete"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Delete Deliverable
          </button>
        </div>
      </div>
    </Modal>
    <!-- 4. DELETE ALL ROADMAP ITEMS CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Roadmap Deliverables"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !!
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Semua Roadmap Deliverables?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong>{{ roadmaps.length }} roadmap deliverable</strong>
              <span v-if="selectedSystem !== 'all'"> pada sistem yang dipilih</span>
              akan dihapus dari visual timeline secara permanen.
            </p>
          </div>
        </div>
        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Total Deliverables:</span>
            <span class="font-bold text-rose-700">{{ roadmaps.length }} items</span>
          </div>
          <div class="flex justify-between mt-1" v-if="selectedSystem !== 'all'">
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold">System yang dipilih saja</span>
          </div>
          <div class="flex justify-between mt-1" v-else>
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold text-rose-600">Seluruh visual timeline</span>
          </div>
        </div>
        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteAllModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteAll"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Semua Deliverables
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'RoadmapView',
  components: { AppIcon, Modal },
  data() {
    return {
      roadmaps: [],
      systems: [],
      selectedSystem: 'all',
      showCreateModal: false,
      showEditModal: false,
      showDeleteModal: false,
      showDeleteAllModal: false,
      newItem: {
        system_id: 'sys-01',
        name: '',
        phase: 'Core Phase',
        quarter: 'Q3 2026',
        start_month: 7,
        end_month: 9,
        progress: 0,
        status: 'Planned',
      },
      editItem: null,
      deleteItem: null,
      phaseOptions: [
        'Foundation',
        'Core Phase',
        'Academic Core',
        'Finance & Billing',
        'Mobile & Portal',
        'AI & Analytics',
        'Enterprise Scale',
        'Security & Hardening',
      ],
      monthOptions: [
        { value: 1, label: '01 - Jan' },
        { value: 2, label: '02 - Feb' },
        { value: 3, label: '03 - Mar' },
        { value: 4, label: '04 - Apr' },
        { value: 5, label: '05 - May' },
        { value: 6, label: '06 - Jun' },
        { value: 7, label: '07 - Jul' },
        { value: 8, label: '08 - Aug' },
        { value: 9, label: '09 - Sep' },
        { value: 10, label: '10 - Oct' },
        { value: 11, label: '11 - Nov' },
        { value: 12, label: '12 - Dec' },
      ],
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchRoadmaps();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
        if (this.systems.length > 0 && !this.newItem.system_id) {
          this.newItem.system_id = this.systems[0].id;
        }
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchRoadmaps() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        const res = await api.get('/roadmaps', { params });
        this.roadmaps = res.data || [];
      } catch (e) {
        console.error('Failed to load roadmaps', e);
      }
    },
    openCreateModal() {
      if (this.systems.length > 0 && !this.newItem.system_id) {
        this.newItem.system_id = this.systems[0].id;
      }
      this.showCreateModal = true;
    },
    async createRoadmap() {
      try {
        await api.post('/roadmaps', this.newItem);
        this.showCreateModal = false;
        this.fetchRoadmaps();
        this.newItem = {
          system_id: this.systems.length ? this.systems[0].id : 'sys-01',
          name: '',
          phase: 'Core Phase',
          quarter: 'Q3 2026',
          start_month: 7,
          end_month: 9,
          progress: 0,
          status: 'Planned',
        };
      } catch (e) {
        console.error('Failed to create roadmap item', e);
      }
    },
    openEditModal(item) {
      this.editItem = JSON.parse(JSON.stringify(item));
      this.showEditModal = true;
    },
    async updateRoadmap() {
      if (!this.editItem) return;
      try {
        await api.put(`/roadmaps/${this.editItem.id}`, this.editItem);
        this.showEditModal = false;
        this.editItem = null;
        this.fetchRoadmaps();
      } catch (e) {
        console.error('Failed to update roadmap item', e);
      }
    },
    openDeleteModal(item) {
      this.deleteItem = item;
      this.showDeleteModal = true;
    },
    async confirmDelete() {
      if (!this.deleteItem) return;
      try {
        try {
          await api.delete(`/roadmaps/${this.deleteItem.id}`);
        } catch (err) {
          await api.post(`/roadmaps/${this.deleteItem.id}/delete`);
        }
        this.showDeleteModal = false;
        this.deleteItem = null;
        this.fetchRoadmaps();
      } catch (e) {
        console.error('Failed to delete roadmap item', e);
      }
    },
    async confirmDeleteAll() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        try {
          await api.delete('/roadmaps/delete-all', { params });
        } catch (e) {
          await api.post('/roadmaps/delete-all', null, { params });
        }
        this.showDeleteAllModal = false;
        this.fetchRoadmaps();
      } catch (e) {
        console.error('Failed to delete all roadmap items', e);
        alert('Gagal hapus semua roadmap: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
    getBarStyle(item) {
      const start = Math.max(1, item.start_month || 1);
      const end = Math.min(12, item.end_month || 12);
      const leftPercent = ((start - 1) / 12) * 100;
      const widthPercent = Math.max(8, ((end - start + 1) / 12) * 100);

      return {
        left: `${leftPercent}%`,
        width: `${widthPercent}%`,
      };
    },
    getBarClass(item) {
      if (item.status === 'Completed' || item.progress === 100) return 'bg-emerald-500';
      if (item.status === 'In Progress') return 'bg-blue-600';
      return 'bg-slate-400';
    },
    getStatusBadge(status) {
      if (status === 'Completed') return 'bg-emerald-100 text-emerald-700';
      if (status === 'In Progress') return 'bg-blue-100 text-blue-700';
      return 'bg-slate-100 text-slate-600';
    },
  },
};
</script>
