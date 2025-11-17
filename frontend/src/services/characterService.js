import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_CHARACTERS_API || '/api/characters';

export const characterService = {
  getAll: async () => {
    const response = await axios.get(`${API_BASE_URL}/characters`);
    return response.data || [];
  },

  getById: async (id) => {
    const response = await axios.get(`${API_BASE_URL}/characters/${id}`);
    return response.data;
  },

  create: async (character) => {
    const response = await axios.post(`${API_BASE_URL}/characters`, character);
    return response.data;
  },

  update: async (id, character) => {
    const response = await axios.put(`${API_BASE_URL}/characters/${id}`, character);
    return response.data;
  },

  delete: async (id) => {
    await axios.delete(`${API_BASE_URL}/characters/${id}`);
  },
};
