<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Milestones & Delivery Schedule</h2>
        <p class="text-xs text-slate-500 mt-0.5">High-level deliverable dates, stage gating, and delivery progress per system</p>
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
          @click="showCreateModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
        >
          <AppIcon name="plus" size="14" className="mr-1.5" />
          Add Milestone
        </button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card flex items-center justify-between">
      <div class="flex items-center space-x-3 text-xs">
        <span class="font-semibold text-slate-500">Filter by System:</span>
        <select
          v-model="selectedSystem"
          @change="fetchMilestones"
          class="bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 font-medium focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="all">All Systems ({{ systems.length }})</option>
          <option v-for="sys in systems" :key="sys.id" :value="sys.id">
            {{ sys.name }}
          </option>
        </select>
      </div>

      <div class="text-xs text-slate-500">
        Total <strong class="text-slate-900">{{ milestones.length }}</strong> Key Milestones Tracked
      </div>
    </div>

    <!-- Milestone Timeline List (Section 12) -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-6 shadow-card">
      <div v-if="milestones.length === 0" class="py-12 text-center text-slate-400 text-xs">
        No milestones found for the selected filter. Click "Add Milestone" to create one.
      </div>

      <div v-else class="relative pl-6 border-l-2 border-slate-200 space-y-8">
        <div
          v-for="mls in milestones"
          :key="mls.id"
          class="relative group"
        >
          <!-- Timeline Marker Circle -->
          <div
            :class="[
              'absolute -left-[31px] top-1 w-4 h-4 rounded-full border-2 border-white flex items-center justify-center ring-2 transition-all',
              mls.status === 'Completed'
                ? 'bg-emerald-500 ring-emerald-200'
                : mls.status === 'In Progress'
                ? 'bg-blue-600 ring-blue-200'
                : mls.status === 'Delayed'
                ? 'bg-rose-500 ring-rose-200'
                : 'bg-slate-300 ring-slate-100'
            ]"
          ></div>

          <!-- Card Content -->
          <div class="bg-slate-50/70 border border-slate-100 rounded-2xl p-4 hover:bg-slate-50 transition-all">
            <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 mb-2">
              <div>
                <span class="text-[10px] font-bold text-blue-600 uppercase tracking-wider block">
                  {{ mls.related_system || mls.system_name || 'System Deliverable' }}
                </span>
                <h3 class="text-sm font-bold text-slate-900 leading-snug">{{ mls.name }}</h3>
              </div>

              <div class="flex items-center space-x-2">
                <span :class="['text-xs font-semibold px-2.5 py-0.5 rounded-full border', getStatusBadge(mls.status)]">
                  {{ mls.status }}
                </span>
                <span class="text-xs font-bold text-slate-800 bg-white px-2.5 py-1 rounded-lg border border-slate-200/80">
                  {{ mls.target_date }}
                </span>

                <!-- Actions: Edit & Delete -->
                <div class="flex items-center ml-2 border-l border-slate-200 pl-2 space-x-1">
                  <button
                    type="button"
                    class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 transition-colors cursor-pointer"
                    title="Edit Milestone"
                    @click="openEditModal(mls)"
                  >
                    <AppIcon name="edit" size="14" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                    title="Delete Milestone"
                    @click="openDeleteModal(mls)"
                  >
                    <AppIcon name="trash" size="14" />
                  </button>
                </div>
              </div>
            </div>

            <p class="text-xs text-slate-500 leading-relaxed mb-3">
              {{ mls.description }}
            </p>

            <!-- Progress Bar -->
            <div class="w-full bg-slate-200/70 rounded-full h-1.5 overflow-hidden mb-2">
              <div
                :class="['h-full rounded-full transition-all duration-500', mls.status === 'Completed' ? 'bg-emerald-500' : mls.status === 'Delayed' ? 'bg-rose-500' : 'bg-blue-600']"
                :style="{ width: `${mls.progress}%` }"
              ></div>
            </div>

            <div class="flex items-center justify-between text-[11px] text-slate-400">
              <span>Owner: <strong class="text-slate-700">{{ mls.owner }}</strong></span>
              <span>Completion: <strong class="text-slate-700">{{ Math.round(mls.progress) }}%</strong></span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 1. CREATE MILESTONE MODAL -->
    <Modal
      :isOpen="showCreateModal"
      title="Add New Milestone"
      subtitle="Define a critical delivery date and target deliverable"
      maxWidth="md"
      @close="showCreateModal = false"
    >
      <form @submit.prevent="createMilestone" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System *</label>
          <select
            v-model="newMls.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.code }} - {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Milestone Name *</label>
          <input
            v-model="newMls.name"
            type="text"
            required
            placeholder="e.g. UAT Sign-off & Pilot Rollout"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Delivery Date *</label>
            <input
              v-model="newMls.target_date"
              type="date"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Status</label>
            <select
              v-model="newMls.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Upcoming">Upcoming</option>
              <option value="In Progress">In Progress</option>
              <option value="Completed">Completed</option>
              <option value="Delayed">Delayed</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Owner / Lead</label>
            <input
              v-model="newMls.owner"
              type="text"
              placeholder="e.g. Arya Wijaya"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Initial Progress (%)</label>
            <input
              v-model.number="newMls.progress"
              type="number"
              min="0"
              max="100"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="newMls.description"
            rows="3"
            placeholder="Detailed deliverable scope and readiness checklist..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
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
            Create Milestone
          </button>
        </div>
      </form>
    </Modal>

    <!-- 2. EDIT MILESTONE MODAL -->
    <Modal
      :isOpen="showEditModal"
      title="Edit Milestone"
      :subtitle="editMls ? `Modifying milestone ${editMls.name}` : ''"
      maxWidth="md"
      @close="showEditModal = false"
    >
      <form v-if="editMls" @submit.prevent="updateMilestone" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System *</label>
          <select
            v-model="editMls.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.code }} - {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Milestone Name *</label>
          <input
            v-model="editMls.name"
            type="text"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Delivery Date *</label>
            <input
              v-model="editMls.target_date"
              type="date"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Status</label>
            <select
              v-model="editMls.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Upcoming">Upcoming</option>
              <option value="In Progress">In Progress</option>
              <option value="Completed">Completed</option>
              <option value="Delayed">Delayed</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Owner / Lead</label>
            <input
              v-model="editMls.owner"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Progress ({{ Math.round(editMls.progress || 0) }}%)</label>
            <div class="flex items-center space-x-2">
              <input
                v-model.number="editMls.progress"
                type="range"
                min="0"
                max="100"
                step="5"
                class="w-full accent-blue-600 cursor-pointer"
              />
              <input
                v-model.number="editMls.progress"
                type="number"
                min="0"
                max="100"
                class="w-16 bg-slate-50 border border-slate-200 rounded-lg px-2 py-1 text-center text-xs font-bold"
              />
            </div>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="editMls.description"
            rows="3"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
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
            Update Milestone
          </button>
        </div>
      </form>
    </Modal>

    <!-- 3. DELETE MILESTONE CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteModal"
      title="Delete Milestone Confirmation"
      maxWidth="md"
      @close="showDeleteModal = false"
    >
      <div v-if="deleteMls" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Delete this milestone?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Are you sure you want to permanently remove <strong class="font-bold">{{ deleteMls.name }}</strong>?
              This action cannot be undone.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Target Date:</span>
            <span class="font-semibold text-slate-800">{{ deleteMls.target_date }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">System:</span>
            <span class="font-semibold text-slate-800">{{ deleteMls.related_system || deleteMls.system_name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Owner:</span>
            <span class="font-semibold text-slate-800">{{ deleteMls.owner }}</span>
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
            Delete Milestone
          </button>
        </div>
      </div>
    </Modal>
    <!-- 4. DELETE ALL MILESTONES CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Milestones"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !!
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Semua Milestones?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong>{{ milestones.length }} milestone</strong>
              <span v-if="selectedSystem !== 'all'"> pada sistem yang dipilih</span>
              akan dihapus permanen dan tidak dapat dikembalikan.
            </p>
          </div>
        </div>
        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Total Milestones:</span>
            <span class="font-bold text-rose-700">{{ milestones.length }} milestones</span>
          </div>
          <div class="flex justify-between mt-1" v-if="selectedSystem !== 'all'">
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold">System yang dipilih saja</span>
          </div>
          <div class="flex justify-between mt-1" v-else>
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold text-rose-600">Seluruh sistem</span>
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
            Hapus Semua Milestones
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
  name: 'MilestonesView',
  components: { AppIcon, Modal },
  data() {
    return {
      milestones: [],
      systems: [],
      selectedSystem: 'all',
      showCreateModal: false,
      newMls: {
        system_id: 'sys-01',
        name: '',
        target_date: '2026-10-31',
        description: '',
        owner: 'Budi Santoso',
        status: 'Upcoming',
        progress: 0,
      },
      showEditModal: false,
      editMls: null,
      showDeleteModal: false,
      deleteMls: null,
      showDeleteAllModal: false,
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchMilestones();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
        if (this.systems.length > 0 && !this.newMls.system_id) {
          this.newMls.system_id = this.systems[0].id;
        }
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchMilestones() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        const res = await api.get('/milestones', { params });
        this.milestones = res.data || [];
        window.dispatchEvent(new CustomEvent('stats-updated'));
      } catch (e) {
        console.error('Failed to load milestones', e);
      }
    },
    getStatusBadge(status) {
      if (status === 'Completed') return 'bg-emerald-50 text-emerald-700 border-emerald-200';
      if (status === 'In Progress') return 'bg-blue-50 text-blue-700 border-blue-200';
      if (status === 'Delayed') return 'bg-rose-50 text-rose-700 border-rose-200';
      return 'bg-slate-100 text-slate-600 border-slate-200';
    },
    async createMilestone() {
      try {
        const selSys = this.systems.find((s) => s.id === this.newMls.system_id);
        await api.post('/milestones', {
          ...this.newMls,
          related_system: selSys ? selSys.name : '',
        });
        this.showCreateModal = false;
        this.fetchMilestones();
        this.newMls = {
          system_id: this.systems.length ? this.systems[0].id : 'sys-01',
          name: '',
          target_date: '2026-10-31',
          description: '',
          owner: 'Budi Santoso',
          status: 'Upcoming',
          progress: 0,
        };
      } catch (e) {
        console.error('Failed to create milestone', e);
      }
    },
    openEditModal(mls) {
      this.editMls = JSON.parse(JSON.stringify(mls));
      this.showEditModal = true;
    },
    async updateMilestone() {
      if (!this.editMls) return;
      try {
        const selSys = this.systems.find((s) => s.id === this.editMls.system_id);
        if (selSys) {
          this.editMls.related_system = selSys.name;
        }
        await api.put(`/milestones/${this.editMls.id}`, this.editMls);
        this.showEditModal = false;
        this.editMls = null;
        this.fetchMilestones();
      } catch (e) {
        console.error('Failed to update milestone', e);
      }
    },
    openDeleteModal(mls) {
      this.deleteMls = mls;
      this.showDeleteModal = true;
    },
    async confirmDelete() {
      if (!this.deleteMls) return;
      try {
        try {
          await api.delete(`/milestones/${this.deleteMls.id}`);
        } catch (err) {
          // fallback to POST delete
          await api.post(`/milestones/${this.deleteMls.id}/delete`);
        }
        this.showDeleteModal = false;
        this.deleteMls = null;
        this.fetchMilestones();
      } catch (e) {
        console.error('Failed to delete milestone', e);
      }
    },
    async confirmDeleteAll() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        try {
          await api.delete('/milestones/delete-all', { params });
        } catch (e) {
          await api.post('/milestones/delete-all', null, { params });
        }
        this.showDeleteAllModal = false;
        this.fetchMilestones();
      } catch (e) {
        console.error('Failed to delete all milestones', e);
        alert('Gagal hapus semua milestones: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
  },
};
</script>
