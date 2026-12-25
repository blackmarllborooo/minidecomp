int countdown(int value) {
    while (value != 0) {
        value -= 1;
    }
    return value;
}

int main(void) {
    return countdown(3);
}
