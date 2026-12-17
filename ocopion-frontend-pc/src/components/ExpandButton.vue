

<template>
  <t-button
    class="com-button-96 com-button-h-36"
    variant="outline"
    :theme="modelValue ? 'primary' : 'default'"
    @click="onToggle"
  >
    <div class="flex items-center gap-1">
      <span>{{ modelValue ? '收起' : '高级搜索' }}</span>
      <ChevronUp v-show="modelValue" class="w-4 h-4" />
      <ChevronDown v-show="!modelValue" class="w-4 h-4" />
    </div>
  </t-button>
</template>

<script setup lang="ts">
import { ChevronDown, ChevronUp } from 'lucide-vue-next'

defineOptions({
  name: 'ExpandButton'
})

interface IProps {
  modelValue: boolean
}

const props = withDefaults(defineProps<IProps>(), {
  modelValue: false
})

const emit = defineEmits(['update:modelValue'])

const onToggle = () => {
  emit('update:modelValue', !props.modelValue)
}
</script>

