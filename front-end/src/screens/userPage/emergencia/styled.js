import { StyleSheet } from 'react-native';

export const styles = StyleSheet.create({
  container: { 
    flex: 1, 
    backgroundColor: '#0A5133',
  },
  
  header: { 
    flexDirection: 'row', 
    alignItems: 'center', 
    justifyContent: 'center',
    paddingHorizontal: 20,
    paddingVertical: 16,
    backgroundColor: '#0A5133',
    borderBottomWidth: 1,
    borderBottomColor: 'rgba(255, 255, 255, 0.12)',
  },
  headerTitleBox: { 
    alignItems: 'center',
    justifyContent: 'center',
  },
  title: { 
    fontSize: 20,
    fontWeight: 'bold',
    color: '#FFFFFF',
    textTransform: 'uppercase',
    letterSpacing: 0.5,
  },
  subtitle: { 
    fontSize: 13, 
    color: '#BFE3D0', 
    marginTop: 4,
  },

  scrollContent: { 
    paddingHorizontal: 20,
    paddingTop: 20,
    paddingBottom: 36,
  },

  section: { 
    marginBottom: 22, 
  },
  sectionTitle: { 
    fontSize: 16, 
    fontWeight: 'bold', 
    color: '#FFFFFF',
    marginBottom: 12, 
    borderBottomWidth: 1, 
    borderBottomColor: 'rgba(255, 255, 255, 0.14)', 
    paddingBottom: 6,
  },

  /* CARDS */
  card: { 
    backgroundColor: '#0F6641', 
    borderRadius: 16,
    padding: 16, 
    marginBottom: 12, 
    borderWidth: 1,
    borderColor: 'rgba(255, 255, 255, 0.12)',
  },
  cardTitle: { 
    fontSize: 16, 
    fontWeight: 'bold', 
    color: '#FFFFFF', 
    marginBottom: 8,
  },
  cardText: { 
    fontSize: 14, 
    color: '#D8F3E5', 
    lineHeight: 22,
    marginBottom: 6,
  },
  highlightText: { 
    fontWeight: 'bold', 
    color: '#4ADE80',
  },
});