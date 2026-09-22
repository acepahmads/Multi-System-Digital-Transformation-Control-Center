<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- View Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Systems Portfolio</h2>
        <p class="text-xs text-slate-500 mt-0.5">Manage, create, edit, and monitor all enterprise software applications and digital platforms</p>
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
          class="inline-flex items-center px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
        >
          <AppIcon name="plus" size="14" className="mr-1.5" />
          Add System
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
            placeholder="Search system by name or code..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg pl-8 pr-3 py-1.5 text-xs text-slate-800 placeholder-slate-400 focus:outline-none focus:border-blue-500"
            @input="fetchSystems"
          />
        </div>

        <!-- Category Dropdown -->
        <select
          v-model="category"
          @change="fetchSystems"
          class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="All">All Categories</option>
          <option value="Education">Education</option>
          <option value="Civic & Smart City">Civic & Smart City</option>
          <option value="Fintech">Fintech</option>
          <option value="Supply Chain">Supply Chain</option>
          <option value="Environmental & IoT">Environmental & IoT</option>
          <option value="AI & Data Science">AI & Data Science</option>
          <option value="Hardware & Firmware">Hardware & Firmware</option>
          <option value="Enterprise Integration">Enterprise Integration</option>
        </select>

        <!-- Status Dropdown -->
        <select
          v-model="status"
          @change="fetchSystems"
          class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="All">All Health Statuses</option>
          <option value="ON TRACK">ON TRACK</option>
          <option value="AT RISK">AT RISK</option>
          <option value="BLOCKED">BLOCKED</option>
        </select>
      </div>

      <!-- View Toggle: Grid / Table -->
      <div class="flex items-center space-x-1 bg-slate-100 p-1 rounded-lg text-xs">
        <button
          type="button"
          :class="['px-2.5 py-1 rounded-md font-medium transition-colors cursor-pointer', viewMode === 'grid' ? 'bg-white text-slate-900 shadow-2xs font-semibold' : 'text-slate-500 hover:text-slate-800']"
          @click="viewMode = 'grid'"
        >
          Grid
        </button>
        <button
          type="button"
          :class="['px-2.5 py-1 rounded-md font-medium transition-colors cursor-pointer', viewMode === 'table' ? 'bg-white text-slate-900 shadow-2xs font-semibold' : 'text-slate-500 hover:text-slate-800']"
          @click="viewMode = 'table'"
        >
          Table
        </button>
      </div>
    </div>

    <!-- Grid View -->
    <div v-if="viewMode === 'grid'" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <SystemCard
        v-for="sys in systems"
        :key="sys.id"
        :system="sys"
        @select="goToDetail(sys)"
        @edit="openEditModal(sys)"
        @delete="openDeleteModal(sys)"
      />
    </div>

    <!-- Table View -->
    <div v-else class="bg-white border border-slate-200/80 rounded-2xl shadow-card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs text-slate-600">
          <thead class="bg-slate-50/70 border-b border-slate-100 uppercase text-[10px] font-bold tracking-wider text-slate-400">
            <tr>
              <th class="py-3 px-4">System</th>
              <th class="py-3 px-4">Category</th>
              <th class="py-3 px-4">Health</th>
              <th class="py-3 px-4">Progress</th>
              <th class="py-3 px-4">Modules</th>
              <th class="py-3 px-4">Phase</th>
              <th class="py-3 px-4">Target Due</th>
              <th class="py-3 px-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr
              v-for="sys in systems"
              :key="sys.id"
              class="hover:bg-slate-50/60 transition-colors"
            >
              <td class="py-3.5 px-4 cursor-pointer" @click="goToDetail(sys)">
                <div class="flex items-center space-x-2.5">
                  <div class="w-8 h-8 rounded-lg flex items-center justify-center text-white shrink-0 shadow-2xs" :style="{ backgroundColor: sys.color || '#2563eb' }">
                    <AppIcon :name="sys.icon || 'layers'" size="16" />
                  </div>
                  <div>
                    <span class="font-bold text-slate-900 block hover:text-blue-600 transition-colors">{{ sys.name }}</span>
                    <span class="font-mono text-[10px] text-slate-400">{{ sys.code }}</span>
                  </div>
                </div>
              </td>
              <td class="py-3.5 px-4">
                <span class="bg-slate-100 text-slate-600 px-2 py-0.5 rounded text-[11px] font-medium">
                  {{ sys.category }}
                </span>
              </td>
              <td class="py-3.5 px-4">
                <HealthBadge :status="sys.status" />
              </td>
              <td class="py-3.5 px-4 w-36">
                <div class="flex items-center space-x-2">
                  <span class="font-bold text-slate-900 w-8">{{ Math.round(sys.progress) }}%</span>
                  <div class="flex-1 bg-slate-100 rounded-full h-1.5 overflow-hidden">
                    <div
                      class="h-full bg-blue-600 rounded-full"
                      :style="{ width: `${sys.progress}%` }"
                    ></div>
                  </div>
                </div>
              </td>
              <td class="py-3.5 px-4 font-semibold text-slate-800">
                {{ sys.modules_count || 0 }}
              </td>
              <td class="py-3.5 px-4 text-slate-600">
                {{ sys.current_phase || 'Development' }}
              </td>
              <td class="py-3.5 px-4 font-medium text-slate-700">
                {{ sys.target_completion }}
              </td>
              <td class="py-3.5 px-4 text-right">
                <div class="flex items-center justify-end space-x-1.5">
                  <button
                    type="button"
                    class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 transition-colors cursor-pointer"
                    title="Inspect Details"
                    @click="goToDetail(sys)"
                  >
                    <AppIcon name="eye" size="14" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 transition-colors cursor-pointer"
                    title="Edit System"
                    @click="openEditModal(sys)"
                  >
                    <AppIcon name="edit" size="14" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                    title="Delete System"
                    @click="openDeleteModal(sys)"
                  >
                    <AppIcon name="trash" size="14" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 1. CREATE SYSTEM MODAL -->
    <Modal
      :isOpen="showCreateModal"
      title="Add New System to Portfolio"
      subtitle="Register a new digital product or platform in the control center"
      maxWidth="xl"
      @close="showCreateModal = false"
    >
      <form @submit.prevent="createSystem" class="space-y-4 text-xs">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Code *</label>
            <input
              v-model="newSys.code"
              type="text"
              required
              placeholder="e.g. SYS-09, ERP-M"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 font-mono"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Name *</label>
            <input
              v-model="newSys.name"
              type="text"
              required
              placeholder="e.g. Smart Logistics & Fleet"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Category</label>
            <select
              v-model="newSys.category"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Education">Education</option>
              <option value="Civic & Smart City">Civic & Smart City</option>
              <option value="Fintech">Fintech</option>
              <option value="Supply Chain">Supply Chain</option>
              <option value="Environmental & IoT">Environmental & IoT</option>
              <option value="AI & Data Science">AI & Data Science</option>
              <option value="Hardware & Firmware">Hardware & Firmware</option>
              <option value="Enterprise Integration">Enterprise Integration</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Health Status</label>
            <select
              v-model="newSys.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer font-semibold"
            >
              <option value="ON TRACK">ON TRACK</option>
              <option value="AT RISK">AT RISK</option>
              <option value="BLOCKED">BLOCKED</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Risk Level</label>
            <select
              v-model="newSys.risk_level"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Low">Low</option>
              <option value="Medium">Medium</option>
              <option value="High">High</option>
              <option value="Critical">Critical</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="newSys.description"
            rows="2.5"
            placeholder="Comprehensive overview of capabilities, architecture, and scope..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 leading-relaxed"
          ></textarea>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Owner / Lead</label>
            <input
              v-model="newSys.owner"
              type="text"
              placeholder="e.g. Lead Architect"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Phase</label>
            <input
              v-model="newSys.current_phase"
              type="text"
              placeholder="e.g. Development, Beta, UAT"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Completion</label>
            <input
              v-model="newSys.target_completion"
              type="text"
              placeholder="e.g. Nov 2026"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Initial Progress (%)</label>
            <input
              v-model.number="newSys.progress"
              type="number"
              min="0"
              max="100"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Milestone</label>
            <input
              v-model="newSys.current_milestone"
              type="text"
              placeholder="e.g. Phase 1 Core"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Accent Color</label>
            <div class="flex items-center space-x-2">
              <input
                v-model="newSys.color"
                type="color"
                class="w-9 h-9 p-0.5 rounded-lg border border-slate-200 cursor-pointer bg-white"
              />
              <input
                v-model="newSys.color"
                type="text"
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 font-mono text-slate-700 text-xs"
              />
            </div>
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
            Save System
          </button>
        </div>
      </form>
    </Modal>

    <!-- 2. EDIT SYSTEM MODAL -->
    <Modal
      :isOpen="showEditModal"
      title="Edit System Parameters"
      :subtitle="editSys ? `Modifying ${editSys.name} (${editSys.code})` : ''"
      maxWidth="xl"
      @close="showEditModal = false"
    >
      <form v-if="editSys" @submit.prevent="updateSystem" class="space-y-4 text-xs">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Code *</label>
            <input
              v-model="editSys.code"
              type="text"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 font-mono"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Name *</label>
            <input
              v-model="editSys.name"
              type="text"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Category</label>
            <select
              v-model="editSys.category"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Education">Education</option>
              <option value="Civic & Smart City">Civic & Smart City</option>
              <option value="Fintech">Fintech</option>
              <option value="Supply Chain">Supply Chain</option>
              <option value="Environmental & IoT">Environmental & IoT</option>
              <option value="AI & Data Science">AI & Data Science</option>
              <option value="Hardware & Firmware">Hardware & Firmware</option>
              <option value="Enterprise Integration">Enterprise Integration</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Health Status</label>
            <select
              v-model="editSys.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer font-semibold"
            >
              <option value="ON TRACK">ON TRACK</option>
              <option value="AT RISK">AT RISK</option>
              <option value="BLOCKED">BLOCKED</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Risk Level</label>
            <select
              v-model="editSys.risk_level"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Low">Low</option>
              <option value="Medium">Medium</option>
              <option value="High">High</option>
              <option value="Critical">Critical</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="editSys.description"
            rows="2.5"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 leading-relaxed"
          ></textarea>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Owner / Lead</label>
            <input
              v-model="editSys.owner"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Phase</label>
            <input
              v-model="editSys.current_phase"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Completion</label>
            <input
              v-model="editSys.target_completion"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Progress (%)</label>
            <input
              v-model.number="editSys.progress"
              type="number"
              min="0"
              max="100"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Milestone</label>
            <input
              v-model="editSys.current_milestone"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Accent Color</label>
            <div class="flex items-center space-x-2">
              <input
                v-model="editSys.color"
                type="color"
                class="w-9 h-9 p-0.5 rounded-lg border border-slate-200 cursor-pointer bg-white"
              />
              <input
                v-model="editSys.color"
                type="text"
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 font-mono text-slate-700 text-xs"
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
            Update System
          </button>
        </div>
      </form>
    </Modal>

    <!-- 3. DELETE CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteModal"
      title="Delete System Confirmation"
      maxWidth="md"
      @close="showDeleteModal = false"
    >
      <div v-if="deleteSys" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Are you sure you want to delete this system?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              You are about to delete <strong class="font-bold">{{ deleteSys.name }} ({{ deleteSys.code }})</strong>.
              This action will also permanently remove its associated modules, tasks, and milestone records.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">System Code:</span>
            <span class="font-mono font-bold text-slate-800">{{ deleteSys.code }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Category:</span>
            <span class="font-semibold text-slate-800">{{ deleteSys.category }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Owner:</span>
            <span class="font-semibold text-slate-800">{{ deleteSys.owner }}</span>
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
            Yes, Delete System
          </button>
        </div>
      </div>
    </Modal>
    <!-- 4. DELETE ALL SYSTEMS CONFIRMATION MODAL -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Systems"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !!
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">DESTRUCTIVE ACTION — Hapus Seluruh Sistem?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong class="font-bold">{{ systems.length }} sistem</strong> beserta seluruh data terkait (milestones, roadmaps, modules, tasks) akan <strong>dihapus permanen</strong> dan tidak dapat dikembalikan.
            </p>
          </div>
        </div>
        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600">
          <p class="font-semibold text-slate-700 mb-1">Data yang akan terhapus:</p>
          <ul class="space-y-1 list-disc list-inside">
            <li>Semua Systems ({{ systems.length }} entri)</li>
            <li>Semua Milestones & Deliverables</li>
            <li>Semua Roadmap Items</li>
            <li>Semua Tasks & Subtasks</li>
          </ul>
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
            Hapus Semua Sistem
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import HealthBadge from '../components/common/HealthBadge.vue';
import SystemCard from '../components/systems/SystemCard.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'SystemsView',
  components: { AppIcon, HealthBadge, SystemCard, Modal },
  data() {
    return {
      systems: [],
      search: '',
      category: 'All',
      status: 'All',
      viewMode: 'grid',

      // Create modal
      showCreateModal: false,
      newSys: {
        code: '',
        name: '',
        category: 'Education',
        description: '',
        owner: '',
        current_phase: 'Development',
        current_milestone: '',
        target_completion: '',
        status: 'ON TRACK',
        risk_level: 'Low',
        progress: 0,
        icon: 'layers',
        color: '#2563eb',
      },

      // Edit modal
      showEditModal: false,
      editSys: null,

      // Delete modal
      showDeleteModal: false,
      deleteSys: null,

      // Delete All modal
      showDeleteAllModal: false,
    };
  },
  mounted() {
    this.fetchSystems();
  },
  methods: {
    async fetchSystems() {
      try {
        const params = {};
        if (this.category !== 'All') params.category = this.category;
        if (this.status !== 'All') params.status = this.status;
        if (this.search) params.search = this.search;

        const res = await api.get('/systems', { params });
        this.systems = res.data || [];
        window.dispatchEvent(new CustomEvent('stats-updated'));
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    goToDetail(sys) {
      this.$router.push(`/systems/${sys.id}`);
    },

    // CREATE
    async createSystem() {
      try {
        await api.post('/systems', this.newSys);
        this.showCreateModal = false;
        this.fetchSystems();
        this.newSys = {
          code: '',
          name: '',
          category: 'Education',
          description: '',
          owner: '',
          current_phase: 'Development',
          current_milestone: '',
          target_completion: '',
          status: 'ON TRACK',
          risk_level: 'Low',
          progress: 0,
          icon: 'layers',
          color: '#2563eb',
        };
      } catch (e) {
        console.error('Failed to create system', e);
        alert('Failed to create system: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // EDIT
    openEditModal(sys) {
      this.editSys = JSON.parse(JSON.stringify(sys));
      this.showEditModal = true;
    },
    async updateSystem() {
      if (!this.editSys) return;
      try {
        await api.put(`/systems/${this.editSys.id}`, this.editSys);
        this.showEditModal = false;
        this.fetchSystems();
      } catch (e) {
        console.error('Failed to update system', e);
        alert('Failed to update system: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // DELETE
    openDeleteModal(sys) {
      this.deleteSys = sys;
      this.showDeleteModal = true;
    },
    async confirmDelete() {
      if (!this.deleteSys) return;
      try {
        await api.delete(`/systems/${this.deleteSys.id}`);
        this.showDeleteModal = false;
        this.fetchSystems();
      } catch (e) {
        // Try fallback POST /delete
        try {
          await api.post(`/systems/${this.deleteSys.id}/delete`);
          this.showDeleteModal = false;
          this.fetchSystems();
          return;
        } catch (err) {
          // continue to error handler
        }

        console.error('Failed to delete system', e);
        if (e.response && e.response.status === 404) {
          alert('Server backend (server.exe) di terminal Anda perlu di-restart untuk mengaktifkan route DELETE. Tekan Ctrl+C di terminal backend lalu jalankan: .\\server_new.exe');
        } else {
          alert('Failed to delete system: ' + (e.response && e.response.data && e.response.data.error || e.message));
        }
      }
    },

    // DELETE ALL
    async confirmDeleteAll() {
      try {
        try {
          await api.delete('/systems/delete-all');
        } catch (e) {
          await api.post('/systems/delete-all');
        }
        this.showDeleteAllModal = false;
        this.fetchSystems();
      } catch (e) {
        console.error('Failed to delete all systems', e);
        alert('Gagal hapus semua: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
  },
};
</script>
