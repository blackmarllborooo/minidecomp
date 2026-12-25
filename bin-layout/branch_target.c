int branch_target(int value) {
    int result = 0;

    if (value == 0) {
        goto special;
    }

    result += 1;

special:
    result += 2;
    result += 3;
    return result;
}

int main(void) {
    return branch_target(0);
}
