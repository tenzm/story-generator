import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_STORIES_API || '/api/stories';

export const storyService = {
  getAll: async () => {
    const response = await axios.get(`${API_BASE_URL}/stories`);
    return response.data || [];
  },

  getById: async (id) => {
    const response = await axios.get(`${API_BASE_URL}/stories/${id}`);
    return response.data;
  },

  generate: async (characterIds, theme) => {
    const response = await axios.post(`${API_BASE_URL}/stories/generate`, {
      character_ids: characterIds,
      theme: theme,
    });
    return response.data;
  },

  delete: async (id) => {
    await axios.delete(`${API_BASE_URL}/stories/${id}`);
  },
};
