<template>
  <Text class="demo-title">Accordion</Text>
  <Accordion initial="a">
    <AccordionItem v-for="section in ['A', 'B', 'C']" :key="section" :item-key="section">
      <template #header>
        <Text :style="{ fontSize: 14, fontWeight: 500, color: '#111827' }">Section {{ section }}</Text>
      </template>
      <Text :style="{ fontSize: 13, color: '#374151', paddingTop: 6, paddingBottom: 6 }">
        Section {{ section }} 的内容，同一时刻只展开一节
      </Text>
    </AccordionItem>
  </Accordion>
</template>
