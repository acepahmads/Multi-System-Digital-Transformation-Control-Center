<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- View Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Task Management Board</h2>
        <p class="text-xs text-slate-500 mt-0.5">Track developer work units, subtask checklists, and release linkage across all systems</p>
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
          @click="showCreateTaskModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors"
        >
          <AppIcon name="plus" size="14" className="mr-1.5" />
          Create Task
        </button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <!-- Search Input -->
        <div class="relative w-64">
          <AppIcon name="search" size="14" className="absolute left-3 top-2.5 text-slate-400" />
          <input
            v-model="search"
            type="text"
            placeholder="Filter tasks by title or branch..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg pl-8 pr-3 py-1.5 text-xs text-slate-800 placeholder-slate-400 focus:outline-none focus:border-blue-500"
            @input="fetchTasks"
          />
        </div>

        <!-- System Filter -->
        <select
          v-model="selectedSystem"
          @change="fetchTasks"
          class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="all">All Systems (8)</option>
          <option v-for="sys in systems" :key="sys.id" :value="sys.id">
            {{ sys.code }} - {{ sys.name }}
          </option>
        </select>

        <!-- Priority Filter -->
        <select
          v-model="selectedPriority"
          @change="fetchTasks"
          class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="all">All Priorities</option>
          <option value="Urgent">Urgent</option>
          <option value="High">High</option>
          <option value="Medium">Medium</option>
          <option value="Low">Low</option>
        </select>
      </div>

      <div class="text-xs text-slate-400">
        Showing <strong class="text-slate-800">{{ tasks.length }}</strong> tasks
      </div>
    </div>

    <!-- 6-Stage Kanban Board (Section 9) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-6 gap-3.5 items-start">
      <div
        v-for="col in columns"
        :key="col.id"
        class="bg-slate-100/70 border border-slate-200/70 rounded-2xl p-3 flex flex-col min-h-[500px]"
      >
        <!-- Column Header -->
        <div class="flex items-center justify-between pb-3 mb-3 border-b border-slate-200/80">
          <div class="flex items-center space-x-2">
            <span :class="['w-2 h-2 rounded-full', col.dotClass]"></span>
            <h3 class="text-xs font-bold uppercase tracking-wider text-slate-700">{{ col.title }}</h3>
          </div>
          <span class="text-[11px] font-mono font-bold bg-white text-slate-600 px-2 py-0.5 rounded-full border border-slate-200/80">
            {{ getTasksForColumn(col.id).length }}
          </span>
        </div>

        <!-- Task List in Column -->
        <div class="space-y-2.5 flex-1 overflow-y-auto max-h-[calc(100vh-280px)] pr-0.5">
          <TaskCard
            v-for="task in getTasksForColumn(col.id)"
            :key="task.id"
            :task="task"
            @open="openTaskDetail"
          />

          <div
            v-if="getTasksForColumn(col.id).length === 0"
            class="h-32 border-2 border-dashed border-slate-200 rounded-xl flex items-center justify-center text-[11px] text-slate-400 italic text-center p-3"
          >
            No tasks in {{ col.title }}
          </div>
        </div>
      </div>
    </div>

    <!-- Task Detail Modal -->
    <TaskDetailModal
      :isOpen="showDetailModal"
      :task="selectedTask"
      @close="showDetailModal = false"
      @task-updated="onTaskUpdated"
      @task-deleted="onTaskDeleted"
    />

    <!-- Create Task Modal -->
    <Modal
      :isOpen="showCreateTaskModal"
      title="Create New Task"
      subtitle="Define a work item with team assignment and priority"
      maxWidth="lg"
      @close="showCreateTaskModal = false"
    >
      <form @submit.prevent="createTask" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System</label>
          <select
            v-model="newTask.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.code }} - {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Task Title</label>
          <input
            v-model="newTask.title"
            type="text"
            required
            placeholder="e.g. Implement Attendance Export API"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="newTask.description"
            rows="3"
            placeholder="Technical details, acceptance criteria, and edge cases..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Assignee / Owner</label>
            <input
              v-model="newTask.owner"
              type="text"
              placeholder="e.g. Budi Santoso"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Team</label>
            <input
              v-model="newTask.team"
              type="text"
              placeholder="e.g. Backend Team"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Initial Status</label>
            <select
              v-model="newTask.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="BACKLOG">BACKLOG</option>
              <option value="TODO">TODO</option>
              <option value="IN PROGRESS">IN PROGRESS</option>
              <option value="REVIEW">REVIEW</option>
              <option value="TESTING">TESTING</option>
              <option value="DONE">DONE</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Priority</label>
            <select
              v-model="newTask.priority"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Urgent">Urgent</option>
              <option value="High">High</option>
              <option value="Medium">Medium</option>
              <option value="Low">Low</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Due Date</label>
            <input
              v-model="newTask.due_date"
              type="date"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showCreateTaskModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs"
          >
            Create Task
          </button>
        </div>
      </form>
    </Modal>
    <!-- Delete All Tasks Modal -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Tasks"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !!
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Semua Tasks?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong>{{ tasks.length }} task</strong>
              <span v-if="selectedSystem !== 'all'"> pada sistem yang dipilih</span>
              beserta subtasks dan komentar akan dihapus permanen.
            </p>
          </div>
        </div>
        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Total Tasks:</span>
            <span class="font-bold text-rose-700">{{ tasks.length }} tasks</span>
          </div>
          <div class="flex justify-between mt-1" v-if="selectedSystem !== 'all'">
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold">System yang dipilih saja</span>
          </div>
          <div class="flex justify-between mt-1" v-else>
            <span class="text-slate-400">Scope:</span>
            <span class="font-semibold text-rose-600">Seluruh sistem (semua tasks)</span>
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
            Hapus Semua Tasks
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import TaskCard from '../components/tasks/TaskCard.vue';
import TaskDetailModal from '../components/tasks/TaskDetailModal.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'TasksView',
  components: { AppIcon, TaskCard, TaskDetailModal, Modal },
  data() {
    return {
      tasks: [],
      systems: [],
      search: '',
      selectedSystem: 'all',
      selectedPriority: 'all',
      selectedTask: null,
      showDetailModal: false,
      showCreateTaskModal: false,
      showDeleteAllModal: false,
      newTask: {
        system_id: 'sys-01',
        title: '',
        description: '',
        owner: 'Budi Santoso',
        team: 'Backend Team',
        priority: 'High',
        status: 'TODO',
        due_date: '2026-09-30',
      },
      columns: [
        { id: 'BACKLOG', title: 'BACKLOG', dotClass: 'bg-slate-400' },
        { id: 'TODO', title: 'TODO', dotClass: 'bg-blue-400' },
        { id: 'IN PROGRESS', title: 'IN PROGRESS', dotClass: 'bg-amber-400' },
        { id: 'REVIEW', title: 'REVIEW', dotClass: 'bg-purple-400' },
        { id: 'TESTING', title: 'TESTING', dotClass: 'bg-teal-400' },
        { id: 'DONE', title: 'DONE', dotClass: 'bg-emerald-500' },
      ],
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchTasks();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchTasks() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        if (this.selectedPriority !== 'all') params.priority = this.selectedPriority;
        if (this.search) params.search = this.search;

        const res = await api.get('/tasks', { params });
        this.tasks = res.data || [];
        window.dispatchEvent(new CustomEvent('stats-updated'));
      } catch (e) {
        console.error('Failed to load tasks', e);
      }
    },
    getTasksForColumn(colId) {
      return this.tasks.filter((t) => t.status === colId);
    },
    openTaskDetail(task) {
      this.selectedTask = task;
      this.showDetailModal = true;
    },
    onTaskUpdated() {
      this.fetchTasks();
    },
    onTaskDeleted() {
      this.showDetailModal = false;
      this.selectedTask = null;
      this.fetchTasks();
    },
    async confirmDeleteAll() {
      try {
        const params = {};
        if (this.selectedSystem !== 'all') params.system_id = this.selectedSystem;
        try {
          await api.delete('/tasks/delete-all', { params });
        } catch (e) {
          await api.post('/tasks/delete-all', null, { params });
        }
        this.showDeleteAllModal = false;
        this.fetchTasks();
      } catch (e) {
        console.error('Failed to delete all tasks', e);
        alert('Gagal hapus semua tasks: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
    async createTask() {
      try {
        await api.post('/tasks', this.newTask);
        this.showCreateTaskModal = false;
        this.fetchTasks();
        this.newTask = {
          system_id: 'sys-01',
          title: '',
          description: '',
          owner: 'Budi Santoso',
          team: 'Backend Team',
          priority: 'High',
          status: 'TODO',
          due_date: '2026-09-30',
        };
      } catch (e) {
        console.error('Failed to create task', e);
      }
    },
  },
};
</script>
